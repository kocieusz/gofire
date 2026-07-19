package gofire

import (
	"context"
	"fmt"

	"cloud.google.com/go/firestore"
)

// RunTransaction executes f inside a Firestore transaction on the
// repository's client. Use Repository.Tx inside f to perform typed
// operations; transactions spanning several repositories work as long as all
// repositories share the same client. Firestore requires every read in a
// transaction to happen before the first write.
func (r Repository[T]) RunTransaction(ctx context.Context, f func(ctx context.Context, tx *firestore.Transaction) error) error {
	if err := r.client.RunTransaction(ctx, f); err != nil {
		return wrap("transaction", err)
	}
	return nil
}

// Tx binds the repository to a running transaction.
//
// The firestore package buffers transactional writes: errors such as
// ErrAlreadyExists for a duplicate create surface from RunTransaction at
// commit time, not from the TxRepository call that queued the write.
func (r Repository[T]) Tx(tx *firestore.Transaction) TxRepository[T] {
	return TxRepository[T]{tx: tx, collection: r.collection}
}

// TxRepository mirrors Repository's operations inside a transaction. The
// firestore.Transaction API carries the transaction's context, so methods do
// not take one.
type TxRepository[T any] struct {
	tx         *firestore.Transaction
	collection *firestore.CollectionRef
}

// Get reads the document with the given ID inside the transaction.
func (t TxRepository[T]) Get(id string) (Document[T], error) {
	if id == "" {
		return Document[T]{}, fmt.Errorf("gofire: tx get: %w", ErrEmptyID)
	}
	snap, err := t.tx.Get(t.collection.Doc(id))
	if err != nil {
		return Document[T]{}, wrap(fmt.Sprintf("tx get %q", id), err)
	}
	return decode[T](snap)
}

// Create buffers an insert of model under an auto-generated ID and returns
// that ID immediately.
func (t TxRepository[T]) Create(model T) (Document[T], error) {
	ref := t.collection.NewDoc()
	if err := t.tx.Create(ref, model); err != nil {
		return Document[T]{}, wrap(fmt.Sprintf("tx create %q", ref.ID), err)
	}
	return Document[T]{ID: ref.ID, Model: model}, nil
}

// CreateWithID buffers an insert of model under the given ID. A duplicate ID
// surfaces as ErrAlreadyExists from RunTransaction at commit time.
func (t TxRepository[T]) CreateWithID(id string, model T) (Document[T], error) {
	if id == "" {
		return Document[T]{}, fmt.Errorf("gofire: tx create: %w", ErrEmptyID)
	}
	if err := t.tx.Create(t.collection.Doc(id), model); err != nil {
		return Document[T]{}, wrap(fmt.Sprintf("tx create %q", id), err)
	}
	return Document[T]{ID: id, Model: model}, nil
}

// Set buffers a create-or-overwrite of the document identified by doc.ID.
func (t TxRepository[T]) Set(doc Document[T]) (Document[T], error) {
	if doc.ID == "" {
		return Document[T]{}, fmt.Errorf("gofire: tx set: %w", ErrEmptyID)
	}
	if err := t.tx.Set(t.collection.Doc(doc.ID), doc.Model); err != nil {
		return Document[T]{}, wrap(fmt.Sprintf("tx set %q", doc.ID), err)
	}
	return doc, nil
}

// Update buffers partial field updates to an existing document. A missing
// document surfaces as ErrNotFound from RunTransaction at commit time.
func (t TxRepository[T]) Update(id string, updates []firestore.Update) error {
	if id == "" {
		return fmt.Errorf("gofire: tx update: %w", ErrEmptyID)
	}
	if err := t.tx.Update(t.collection.Doc(id), updates); err != nil {
		return wrap(fmt.Sprintf("tx update %q", id), err)
	}
	return nil
}

// Delete buffers removal of the document with the given ID.
func (t TxRepository[T]) Delete(id string) error {
	if id == "" {
		return fmt.Errorf("gofire: tx delete: %w", ErrEmptyID)
	}
	if err := t.tx.Delete(t.collection.Doc(id)); err != nil {
		return wrap(fmt.Sprintf("tx delete %q", id), err)
	}
	return nil
}
