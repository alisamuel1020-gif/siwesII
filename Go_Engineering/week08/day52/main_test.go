package main

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestTransferWithRetryRejectsInvalidAmounts(t *testing.T) {
	tests := []struct {
		name   string
		amount float64
	}{
		{
			name:   "zero amount",
			amount: 0,
		},
		{
			name:   "negative amount",
			amount: -100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := transferWithRetry(
				context.Background(),
				nil,
				1,
				2,
				tt.amount,
			)

			if err == nil {
				t.Fatal("expected an error for an invalid transfer amount")
			}
		})
	}
}

func TestIsSerializationFailure(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{
			name: "serialization failure",
			err: &pgconn.PgError{
				Code: "40001",
			},
			expected: true,
		},
		{
			name: "unique constraint violation",
			err: &pgconn.PgError{
				Code: "23505",
			},
			expected: false,
		},
		{
			name:     "ordinary error",
			err:      errors.New("database connection failed"),
			expected: false,
		},
		{
			name:     "nil error",
			err:      nil,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isSerializationFailure(tt.err)

			if got != tt.expected {
				t.Errorf(
					"isSerializationFailure() = %v, want %v",
					got,
					tt.expected,
				)
			}
		})
	}
}

func TestIsSerializationFailureWrappedError(t *testing.T) {
	pgErr := &pgconn.PgError{
		Code: "40001",
	}

	wrappedErr := errors.Join(
		errors.New("transaction failed"),
		pgErr,
	)

	if !isSerializationFailure(wrappedErr) {
		t.Fatal("expected wrapped serialization failure to be recognised")
	}
}
