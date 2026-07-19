package gofire

import (
	"errors"
	"strings"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestWrapTranslatesStatusCodes(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		sentinel error
	}{
		{name: "not found", err: status.Error(codes.NotFound, "missing"), sentinel: ErrNotFound},
		{name: "already exists", err: status.Error(codes.AlreadyExists, "taken"), sentinel: ErrAlreadyExists},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wrapped := wrap("get \"abc\"", tt.err)

			if !errors.Is(wrapped, tt.sentinel) {
				t.Errorf("wrapped error does not match sentinel %v: %v", tt.sentinel, wrapped)
			}
			if !errors.Is(wrapped, tt.err) {
				t.Errorf("wrapped error lost the underlying error: %v", wrapped)
			}
			if got := status.Code(wrapped); got != status.Code(tt.err) {
				t.Errorf("status code not preserved: got %v, want %v", got, status.Code(tt.err))
			}
		})
	}
}

func TestWrapPassesThroughUnknownErrors(t *testing.T) {
	underlying := errors.New("connection reset")
	wrapped := wrap("set \"abc\"", underlying)

	if !errors.Is(wrapped, underlying) {
		t.Fatalf("wrapped error lost the underlying error: %v", wrapped)
	}
	if errors.Is(wrapped, ErrNotFound) || errors.Is(wrapped, ErrAlreadyExists) {
		t.Fatalf("plain error must not match a sentinel: %v", wrapped)
	}
	if !strings.Contains(wrapped.Error(), `set "abc"`) {
		t.Fatalf("wrapped error is missing operation context: %v", wrapped)
	}
}
