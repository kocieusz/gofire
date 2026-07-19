package gofire

import (
	"errors"
	"fmt"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Sentinel errors returned by repository operations. Sentinels are wrapped
// together with the underlying Firestore error, so errors.Is matches the
// sentinel while status.Code still resolves the original gRPC status.
var (
	// ErrNotFound reports that the requested document does not exist.
	ErrNotFound = errors.New("document not found")
	// ErrAlreadyExists reports a create targeting an ID that is taken.
	ErrAlreadyExists = errors.New("document already exists")
	// ErrEmptyID reports an operation that requires a document ID but
	// received an empty string.
	ErrEmptyID = errors.New("document id is empty")
)

// wrap contextualises err with the failed operation and attaches the
// matching sentinel for well-known Firestore status codes.
func wrap(op string, err error) error {
	switch status.Code(err) {
	case codes.NotFound:
		return fmt.Errorf("gofire: %s: %w: %w", op, ErrNotFound, err)
	case codes.AlreadyExists:
		return fmt.Errorf("gofire: %s: %w: %w", op, ErrAlreadyExists, err)
	default:
		return fmt.Errorf("gofire: %s: %w", op, err)
	}
}
