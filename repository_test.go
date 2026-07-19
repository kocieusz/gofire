package gofire

import (
	"errors"
	"testing"

	"cloud.google.com/go/firestore"
)

type testModel struct {
	Name string `firestore:"name"`
}

func TestNewRepositoryValidatesInput(t *testing.T) {
	tests := []struct {
		name string
		path string
	}{
		{name: "empty path", path: ""},
		{name: "whitespace path", path: "   "},
		{name: "nil client", path: "users"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewRepository[testModel](nil, tt.path)
			if err == nil {
				t.Fatal("expected an error, got nil")
			}
		})
	}
}

// Empty-ID validation must short-circuit before any Firestore call, so a zero
// Repository is enough to exercise it.
func TestEmptyIDIsRejectedBeforeAnyCall(t *testing.T) {
	ctx := t.Context()
	var repo Repository[testModel]

	tests := []struct {
		name string
		call func() error
	}{
		{name: "get", call: func() error { _, err := repo.Get(ctx, ""); return err }},
		{name: "create with id", call: func() error { _, err := repo.CreateWithID(ctx, "", testModel{}); return err }},
		{name: "set", call: func() error { _, err := repo.Set(ctx, Document[testModel]{}); return err }},
		{name: "update", call: func() error { return repo.Update(ctx, "", nil) }},
		{name: "delete", call: func() error { return repo.Delete(ctx, "") }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.call(); !errors.Is(err, ErrEmptyID) {
				t.Fatalf("expected ErrEmptyID, got %v", err)
			}
		})
	}
}

func TestTxEmptyIDIsRejectedBeforeAnyCall(t *testing.T) {
	var txRepo TxRepository[testModel]

	tests := []struct {
		name string
		call func() error
	}{
		{name: "get", call: func() error { _, err := txRepo.Get(""); return err }},
		{name: "create with id", call: func() error { _, err := txRepo.CreateWithID("", testModel{}); return err }},
		{name: "set", call: func() error { _, err := txRepo.Set(Document[testModel]{}); return err }},
		{name: "update", call: func() error { return txRepo.Update("", []firestore.Update{}) }},
		{name: "delete", call: func() error { return txRepo.Delete("") }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.call(); !errors.Is(err, ErrEmptyID) {
				t.Fatalf("expected ErrEmptyID, got %v", err)
			}
		})
	}
}
