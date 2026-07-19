// Package gofire is a small, typed repository layer over Google Cloud
// Firestore.
//
// A Repository[T] binds one Go struct type to one Firestore collection and
// exposes the usual document operations: Create, Get, Set, Update, Delete,
// queries - returning typed Document[T] values instead of raw snapshots.
// Transactional variants of the same operations are available through
// Repository.Tx.
//
// Errors carry both a gofire sentinel (ErrNotFound, ErrAlreadyExists,
// ErrEmptyID) and the underlying Firestore error, so callers can branch with
// errors.Is and still reach the gRPC status when they need it.
package gofire

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"cloud.google.com/go/firestore"
	"google.golang.org/api/iterator"
)

// Document pairs a decoded model with the ID of the Firestore document it was
// read from or written to.
type Document[T any] struct {
	ID    string
	Model T
}

// Repository is a typed wrapper around a single Firestore collection. The
// type parameter T is the struct that maps to the collection's documents via
// `firestore` struct tags. The zero value is not usable; construct one with
// NewRepository.
type Repository[T any] struct {
	client     *firestore.Client
	collection *firestore.CollectionRef
}

// NewRepository binds T to the collection at collectionPath. The path may
// name a top-level collection ("users") or a subcollection
// ("users/alice/orders"); Firestore requires an odd number of segments.
func NewRepository[T any](client *firestore.Client, collectionPath string) (Repository[T], error) {
	if strings.TrimSpace(collectionPath) == "" {
		return Repository[T]{}, errors.New("gofire: collection path is empty")
	}
	if client == nil {
		return Repository[T]{}, errors.New("gofire: firestore client is nil")
	}
	collection := client.Collection(collectionPath)
	if collection == nil {
		return Repository[T]{}, fmt.Errorf("gofire: invalid collection path %q", collectionPath)
	}
	return Repository[T]{client: client, collection: collection}, nil
}

// Collection exposes the underlying collection reference for needs the
// repository does not cover.
func (r Repository[T]) Collection() *firestore.CollectionRef {
	return r.collection
}

// Get retrieves the document with the given ID.
func (r Repository[T]) Get(ctx context.Context, id string) (Document[T], error) {
	if id == "" {
		return Document[T]{}, fmt.Errorf("gofire: get: %w", ErrEmptyID)
	}
	snap, err := r.collection.Doc(id).Get(ctx)
	if err != nil {
		return Document[T]{}, wrap(fmt.Sprintf("get %q", id), err)
	}
	return decode[T](snap)
}

// Create inserts model as a new document with an auto-generated ID and
// returns that ID.
func (r Repository[T]) Create(ctx context.Context, model T) (Document[T], error) {
	ref := r.collection.NewDoc()
	if _, err := ref.Create(ctx, model); err != nil {
		return Document[T]{}, wrap(fmt.Sprintf("create %q", ref.ID), err)
	}
	return Document[T]{ID: ref.ID, Model: model}, nil
}

// CreateWithID inserts model under the given ID and fails with
// ErrAlreadyExists if a document with that ID is already present.
func (r Repository[T]) CreateWithID(ctx context.Context, id string, model T) (Document[T], error) {
	if id == "" {
		return Document[T]{}, fmt.Errorf("gofire: create: %w", ErrEmptyID)
	}
	if _, err := r.collection.Doc(id).Create(ctx, model); err != nil {
		return Document[T]{}, wrap(fmt.Sprintf("create %q", id), err)
	}
	return Document[T]{ID: id, Model: model}, nil
}

// Set creates or fully overwrites the document identified by doc.ID.
func (r Repository[T]) Set(ctx context.Context, doc Document[T]) (Document[T], error) {
	if doc.ID == "" {
		return Document[T]{}, fmt.Errorf("gofire: set: %w", ErrEmptyID)
	}
	if _, err := r.collection.Doc(doc.ID).Set(ctx, doc.Model); err != nil {
		return Document[T]{}, wrap(fmt.Sprintf("set %q", doc.ID), err)
	}
	return doc, nil
}

// Update applies partial field updates to an existing document. It fails
// with ErrNotFound if the document does not exist.
func (r Repository[T]) Update(ctx context.Context, id string, updates []firestore.Update) error {
	if id == "" {
		return fmt.Errorf("gofire: update: %w", ErrEmptyID)
	}
	if _, err := r.collection.Doc(id).Update(ctx, updates); err != nil {
		return wrap(fmt.Sprintf("update %q", id), err)
	}
	return nil
}

// Delete removes the document with the given ID. Deleting a document that
// does not exist is not an error, mirroring Firestore semantics.
func (r Repository[T]) Delete(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("gofire: delete: %w", ErrEmptyID)
	}
	if _, err := r.collection.Doc(id).Delete(ctx); err != nil {
		return wrap(fmt.Sprintf("delete %q", id), err)
	}
	return nil
}

// Query returns the collection's base query for callers to refine with
// Where, OrderBy, Limit, and friends. Decode the result with Documents.
func (r Repository[T]) Query() firestore.Query {
	return r.collection.Query
}

// Documents runs query and decodes every result into a Document[T].
func (r Repository[T]) Documents(ctx context.Context, query firestore.Query) ([]Document[T], error) {
	iter := query.Documents(ctx)
	defer iter.Stop()

	var docs []Document[T]
	for {
		snap, err := iter.Next()
		if errors.Is(err, iterator.Done) {
			return docs, nil
		}
		if err != nil {
			return nil, wrap("query", err)
		}
		doc, err := decode[T](snap)
		if err != nil {
			return nil, err
		}
		docs = append(docs, doc)
	}
}

// GetAll returns every document in the collection. Use with care on large
// collections; prefer Documents with a limited query.
func (r Repository[T]) GetAll(ctx context.Context) ([]Document[T], error) {
	return r.Documents(ctx, r.collection.Query)
}

func decode[T any](snap *firestore.DocumentSnapshot) (Document[T], error) {
	var model T
	if err := snap.DataTo(&model); err != nil {
		return Document[T]{}, fmt.Errorf("gofire: decode %q: %w", snap.Ref.ID, err)
	}
	return Document[T]{ID: snap.Ref.ID, Model: model}, nil
}
