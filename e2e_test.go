package gofire_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"cloud.google.com/go/firestore"
	"github.com/kocieusz/gofire"
)

// The tests in this file exercise the library against a real Firestore
// emulator. They skip themselves unless FIRESTORE_EMULATOR_HOST is set; run
// `task test-e2e` to start the emulator, run everything, and tear it down.

type ticket struct {
	Title string `firestore:"title"`
	Votes int    `firestore:"votes"`
	Open  bool   `firestore:"open"`
}

func emulatorClient(t *testing.T) *firestore.Client {
	t.Helper()
	if os.Getenv("FIRESTORE_EMULATOR_HOST") == "" {
		t.Skip("FIRESTORE_EMULATOR_HOST is not set; run `task test-e2e` or start the emulator with `task emulator-up`")
	}

	client, err := firestore.NewClient(t.Context(), "gofire-e2e")
	if err != nil {
		t.Fatalf("create firestore client: %v", err)
	}
	t.Cleanup(func() {
		if err := client.Close(); err != nil {
			t.Errorf("close firestore client: %v", err)
		}
	})
	return client
}

// ticketRepo returns a repository over a collection name unique to this test
// run, so tests stay isolated without needing to reset the emulator.
func ticketRepo(t *testing.T, client *firestore.Client) gofire.Repository[ticket] {
	t.Helper()
	name := fmt.Sprintf("tickets-%s-%d",
		strings.ToLower(strings.ReplaceAll(t.Name(), "/", "-")),
		time.Now().UnixNano(),
	)
	repo, err := gofire.NewRepository[ticket](client, name)
	if err != nil {
		t.Fatalf("create repository: %v", err)
	}
	return repo
}

func TestE2ECreateAndGet(t *testing.T) {
	ctx := t.Context()
	repo := ticketRepo(t, emulatorClient(t))

	want := ticket{Title: "Fix login flow", Votes: 3, Open: true}
	created, err := repo.Create(ctx, want)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == "" {
		t.Fatal("create returned an empty document ID")
	}

	got, err := repo.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Model != want {
		t.Fatalf("roundtrip mismatch: got %+v, want %+v", got.Model, want)
	}
}

func TestE2EGetNotFound(t *testing.T) {
	ctx := t.Context()
	repo := ticketRepo(t, emulatorClient(t))

	_, err := repo.Get(ctx, "does-not-exist")
	if !errors.Is(err, gofire.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestE2ECreateWithIDRejectsDuplicates(t *testing.T) {
	ctx := t.Context()
	repo := ticketRepo(t, emulatorClient(t))

	if _, err := repo.CreateWithID(ctx, "ticket-1", ticket{Title: "first"}); err != nil {
		t.Fatalf("first create: %v", err)
	}
	_, err := repo.CreateWithID(ctx, "ticket-1", ticket{Title: "second"})
	if !errors.Is(err, gofire.ErrAlreadyExists) {
		t.Fatalf("expected ErrAlreadyExists, got %v", err)
	}
}

func TestE2ESetUpsertsAndOverwrites(t *testing.T) {
	ctx := t.Context()
	repo := ticketRepo(t, emulatorClient(t))

	doc := gofire.Document[ticket]{ID: "ticket-1", Model: ticket{Title: "v1", Open: true}}
	if _, err := repo.Set(ctx, doc); err != nil {
		t.Fatalf("set (create): %v", err)
	}

	doc.Model.Title = "v2"
	if _, err := repo.Set(ctx, doc); err != nil {
		t.Fatalf("set (overwrite): %v", err)
	}

	got, err := repo.Get(ctx, "ticket-1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Model.Title != "v2" {
		t.Fatalf("expected overwritten title %q, got %q", "v2", got.Model.Title)
	}
}

func TestE2EUpdate(t *testing.T) {
	ctx := t.Context()
	repo := ticketRepo(t, emulatorClient(t))

	created, err := repo.Create(ctx, ticket{Title: "stale", Votes: 1, Open: true})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	err = repo.Update(ctx, created.ID, []firestore.Update{
		{Path: "votes", Value: 10},
		{Path: "open", Value: false},
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}

	got, err := repo.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Model.Votes != 10 || got.Model.Open {
		t.Fatalf("update not applied: %+v", got.Model)
	}
	if got.Model.Title != "stale" {
		t.Fatalf("update touched an unrelated field: %+v", got.Model)
	}
}

func TestE2EUpdateMissingDocument(t *testing.T) {
	ctx := t.Context()
	repo := ticketRepo(t, emulatorClient(t))

	err := repo.Update(ctx, "does-not-exist", []firestore.Update{{Path: "votes", Value: 1}})
	if !errors.Is(err, gofire.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestE2EDelete(t *testing.T) {
	ctx := t.Context()
	repo := ticketRepo(t, emulatorClient(t))

	created, err := repo.Create(ctx, ticket{Title: "temp"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	if err := repo.Delete(ctx, created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := repo.Get(ctx, created.ID); !errors.Is(err, gofire.ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}

	// Firestore treats deleting a missing document as a no-op.
	if err := repo.Delete(ctx, "does-not-exist"); err != nil {
		t.Fatalf("delete of missing document should not fail, got %v", err)
	}
}

func TestE2EGetAllAndQuery(t *testing.T) {
	ctx := t.Context()
	repo := ticketRepo(t, emulatorClient(t))

	seed := []ticket{
		{Title: "open a", Votes: 1, Open: true},
		{Title: "open b", Votes: 2, Open: true},
		{Title: "closed", Votes: 3, Open: false},
	}
	for _, model := range seed {
		if _, err := repo.Create(ctx, model); err != nil {
			t.Fatalf("seed create: %v", err)
		}
	}

	all, err := repo.GetAll(ctx)
	if err != nil {
		t.Fatalf("get all: %v", err)
	}
	if len(all) != len(seed) {
		t.Fatalf("get all: got %d documents, want %d", len(all), len(seed))
	}

	open, err := repo.Documents(ctx, repo.Query().Where("open", "==", true))
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	if len(open) != 2 {
		t.Fatalf("query: got %d open tickets, want 2", len(open))
	}
	for _, doc := range open {
		if !doc.Model.Open {
			t.Fatalf("query returned a closed ticket: %+v", doc)
		}
	}
}

func TestE2ETransactionCommitsAtomically(t *testing.T) {
	ctx := t.Context()
	client := emulatorClient(t)
	tickets := ticketRepo(t, client)
	audit := ticketRepo(t, client)

	var ticketDoc, auditDoc gofire.Document[ticket]
	err := tickets.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		var err error
		ticketDoc, err = tickets.Tx(tx).Create(ticket{Title: "tracked", Open: true})
		if err != nil {
			return err
		}
		auditDoc, err = audit.Tx(tx).CreateWithID(ticketDoc.ID, ticket{Title: "audit: tracked"})
		return err
	})
	if err != nil {
		t.Fatalf("transaction: %v", err)
	}

	if _, err := tickets.Get(ctx, ticketDoc.ID); err != nil {
		t.Fatalf("ticket missing after commit: %v", err)
	}
	if _, err := audit.Get(ctx, auditDoc.ID); err != nil {
		t.Fatalf("audit record missing after commit: %v", err)
	}
}

func TestE2ETransactionRollsBackOnError(t *testing.T) {
	ctx := t.Context()
	repo := ticketRepo(t, emulatorClient(t))

	rollback := errors.New("abort on purpose")
	var buffered gofire.Document[ticket]
	err := repo.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		var err error
		buffered, err = repo.Tx(tx).Create(ticket{Title: "never lands"})
		if err != nil {
			return err
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatalf("expected the rollback error, got %v", err)
	}

	if _, err := repo.Get(ctx, buffered.ID); !errors.Is(err, gofire.ErrNotFound) {
		t.Fatalf("buffered write must not survive a rollback, got %v", err)
	}
}

func TestE2ETransactionDuplicateCreateFailsAtCommit(t *testing.T) {
	ctx := t.Context()
	repo := ticketRepo(t, emulatorClient(t))

	if _, err := repo.CreateWithID(ctx, "ticket-1", ticket{Title: "existing"}); err != nil {
		t.Fatalf("seed create: %v", err)
	}

	err := repo.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		_, err := repo.Tx(tx).CreateWithID("ticket-1", ticket{Title: "duplicate"})
		return err
	})
	if !errors.Is(err, gofire.ErrAlreadyExists) {
		t.Fatalf("expected ErrAlreadyExists from commit, got %v", err)
	}
}

func TestE2ETransactionReadThenWrite(t *testing.T) {
	ctx := t.Context()
	repo := ticketRepo(t, emulatorClient(t))

	created, err := repo.Create(ctx, ticket{Title: "counter", Votes: 1})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	err = repo.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		txRepo := repo.Tx(tx)
		current, err := txRepo.Get(created.ID)
		if err != nil {
			return err
		}
		return txRepo.Update(created.ID, []firestore.Update{
			{Path: "votes", Value: current.Model.Votes + 1},
		})
	})
	if err != nil {
		t.Fatalf("transaction: %v", err)
	}

	got, err := repo.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Model.Votes != 2 {
		t.Fatalf("expected votes to reach 2, got %d", got.Model.Votes)
	}
}

func TestE2EInvalidCollectionPath(t *testing.T) {
	client := emulatorClient(t)

	// An even number of segments names a document, not a collection.
	if _, err := gofire.NewRepository[ticket](client, "tickets/ticket-1"); err == nil {
		t.Fatal("expected an error for a document path, got nil")
	}
}
