# gofire

[![CI](https://github.com/kocieusz/gofire/actions/workflows/ci.yml/badge.svg)](https://github.com/kocieusz/gofire/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/kocieusz/gofire.svg)](https://pkg.go.dev/github.com/kocieusz/gofire)

Typed repositories for Google Cloud Firestore. `gofire` binds a Go struct to a
collection and gives you Create, Get, Set, Update, Delete, queries, and
transactions returning `Document[T]` values instead of raw snapshots; one small
package over the official client, no codegen, no reflection beyond the client's
own decoding.

```go
type User struct {
    Name  string `firestore:"name"`
    Email string `firestore:"email"`
}

users, err := gofire.NewRepository[User](client, "users")
if err != nil {
    return err
}

created, err := users.Create(ctx, User{Name: "Ada", Email: "ada@example.com"})
if err != nil {
    return err
}

doc, err := users.Get(ctx, created.ID)
// doc.ID    -> the Firestore document ID
// doc.Model -> a typed User, decoded for you
```

## Install

Requires Go 1.26+:

```sh
go get github.com/kocieusz/gofire
```

## API overview

| Method | Behaviour |
|---|---|
| `Create(ctx, model)` | Insert under an auto-generated ID |
| `CreateWithID(ctx, id, model)` | Insert under a chosen ID; `ErrAlreadyExists` if taken |
| `Get(ctx, id)` | Load one document; `ErrNotFound` if missing |
| `Set(ctx, doc)` | Create or fully overwrite by `doc.ID` |
| `Update(ctx, id, updates)` | Partial field updates; `ErrNotFound` if missing |
| `Delete(ctx, id)` | Remove; deleting a missing document is a no-op |
| `Query()` / `Documents(ctx, q)` | Build a Firestore query, decode results typed |
| `GetAll(ctx)` | Every document in the collection |
| `RunTransaction(ctx, fn)` / `Tx(tx)` | Transactions, see below |
| `Collection()` | Escape hatch to the raw `*firestore.CollectionRef` |

## Error handling

Failures wrap a `gofire` sentinel **and** the underlying Firestore error, so
`errors.Is` works against the sentinel while `status.Code` still resolves the
original gRPC status:

```go
doc, err := users.Get(ctx, id)
switch {
case errors.Is(err, gofire.ErrNotFound):
    // 404 for your caller
case err != nil:
    // infrastructure problem; log and bail
}
```

Sentinels: `ErrNotFound`, `ErrAlreadyExists`, `ErrEmptyID`.

## Queries

`Query()` returns the collection's base `firestore.Query`; refine it with the
official client's `Where`, `OrderBy`, `Limit`, and friends, then decode the
result set with `Documents`:

```go
paying, err := users.Documents(ctx, users.Query().
    Where("plan", "==", "pro").
    OrderBy("name", firestore.Asc).
    Limit(50))
```

## Transactions

`Tx(tx)` binds a repository to a running transaction. Transactions can span
several repositories as long as they share the same client; Firestore requires
all reads before the first write, and buffered write errors (for example a
duplicate create) surface from `RunTransaction` at commit time:

```go
err := users.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
    created, err := users.Tx(tx).Create(User{Name: "Grace"})
    if err != nil {
        return err
    }
    _, err = memberships.Tx(tx).CreateWithID(created.ID, Membership{Role: "owner"})
    return err
})
```

Returning an error from the function rolls the whole transaction back.

## Testing

Unit tests run with plain `go test ./...`. The end-to-end suite runs the same
command against the official Firestore emulator and skips itself when
`FIRESTORE_EMULATOR_HOST` is not set.

With [Task](https://taskfile.dev) and Docker installed:

```sh
task test        # unit tests only
task test-e2e    # start emulator, run everything, tear it down
```

Or by hand:

```sh
docker compose up --wait firestore
FIRESTORE_EMULATOR_HOST=127.0.0.1:8080 go test ./...
docker compose down --volumes
```

## Development

```sh
task            # list all tasks
task lint       # golangci-lint
task tidy       # go mod tidy
```

CI runs vet, unit tests, lint, and the emulator suite on every push and PR.

## Contributing

gofire is open source but closed to external pull requests; see
[CONTRIBUTING.md](CONTRIBUTING.md). Bug reports and ideas are very welcome as
[issues](https://github.com/kocieusz/gofire/issues).

## License

[Apache 2.0](LICENSE)
