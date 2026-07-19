package gofire_test

import (
	"context"
	"fmt"
	"log"

	"cloud.google.com/go/firestore"
	"github.com/kocieusz/gofire"
)

type user struct {
	Name  string `firestore:"name"`
	Email string `firestore:"email"`
	Plan  string `firestore:"plan"`
}

func ExampleNewRepository() {
	ctx := context.Background()

	client, err := firestore.NewClient(ctx, "my-project")
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	users, err := gofire.NewRepository[user](client, "users")
	if err != nil {
		log.Fatal(err)
	}

	created, err := users.Create(ctx, user{Name: "Ada", Email: "ada@example.com", Plan: "free"})
	if err != nil {
		log.Fatal(err)
	}

	loaded, err := users.Get(ctx, created.ID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(loaded.Model.Name)
}

func ExampleRepository_Documents() {
	ctx := context.Background()

	client, err := firestore.NewClient(ctx, "my-project")
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	users, err := gofire.NewRepository[user](client, "users")
	if err != nil {
		log.Fatal(err)
	}

	paying, err := users.Documents(ctx, users.Query().Where("plan", "==", "pro").Limit(10))
	if err != nil {
		log.Fatal(err)
	}
	for _, doc := range paying {
		fmt.Println(doc.ID, doc.Model.Email)
	}
}

func ExampleRepository_RunTransaction() {
	ctx := context.Background()

	client, err := firestore.NewClient(ctx, "my-project")
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	users, err := gofire.NewRepository[user](client, "users")
	if err != nil {
		log.Fatal(err)
	}
	memberships, err := gofire.NewRepository[map[string]string](client, "memberships")
	if err != nil {
		log.Fatal(err)
	}

	// Create a user and their membership atomically: either both documents
	// land, or neither does.
	err = users.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		created, err := users.Tx(tx).Create(user{Name: "Grace", Email: "grace@example.com"})
		if err != nil {
			return err
		}
		_, err = memberships.Tx(tx).CreateWithID(created.ID, map[string]string{"role": "owner"})
		return err
	})
	if err != nil {
		log.Fatal(err)
	}
}
