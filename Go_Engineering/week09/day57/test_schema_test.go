package integration

import (
	"context"
	"database/sql"
	"fmt"
)

func createTestSchema(ctx context.Context, db *sql.DB) error {
	const schema = `
		CREATE TABLE users (
			id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			name TEXT NOT NULL,
			email TEXT NOT NULL UNIQUE,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`

	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("create users table: %w", err)
	}

	return nil
}
