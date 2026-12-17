package integration

import (
	"context"
	"database/sql"
	"net/url"
	"os"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

const (
	expectedTestDatabase = "day56_test_db"
	expectedTestHost     = "127.0.0.1"
	expectedTestPort     = "5434"
)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping PostgreSQL integration test")
	}

	parsedURL, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("parse TEST_DATABASE_URL: %v", err)
	}

	if parsedURL.Scheme != "postgres" && parsedURL.Scheme != "postgresql" {
		t.Fatalf("unsafe test database scheme: %q", parsedURL.Scheme)
	}

	if parsedURL.Hostname() != expectedTestHost {
		t.Fatalf(
			"unsafe test database host: expected %q, got %q",
			expectedTestHost,
			parsedURL.Hostname(),
		)
	}

	if parsedURL.Port() != expectedTestPort {
		t.Fatalf(
			"unsafe test database port: expected %q, got %q",
			expectedTestPort,
			parsedURL.Port(),
		)
	}

	if parsedURL.Path != "/"+expectedTestDatabase {
		t.Fatalf(
			"unsafe test database name: expected %q, got %q",
			"/"+expectedTestDatabase,
			parsedURL.Path,
		)
	}

	if parsedURL.User == nil || parsedURL.User.Username() != "day55_user" {
		t.Fatal("unsafe test database user")
	}

	query := parsedURL.Query()
	for _, key := range []string{
		"host",
		"port",
		"dbname",
		"database",
		"user",
		"service",
		"servicefile",
	} {
		if query.Has(key) {
			t.Fatalf("unsafe TEST_DATABASE_URL override: %q", key)
		}
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}

	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var databaseName string
	var databaseUser string

	if err := db.QueryRowContext(
		ctx,
		"SELECT current_database(), current_user",
	).Scan(&databaseName, &databaseUser); err != nil {
		t.Fatalf("verify test database connection: %v", err)
	}

	if databaseName != expectedTestDatabase {
		t.Fatalf(
			"connected to unsafe database %q; expected %q",
			databaseName,
			expectedTestDatabase,
		)
	}

	if databaseUser != "day55_user" {
		t.Fatalf("connected as unexpected database user %q", databaseUser)
	}

	const schema = `
		CREATE TABLE IF NOT EXISTS users (
			id BIGSERIAL PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			email VARCHAR(255) NOT NULL UNIQUE,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`

	if _, err := db.ExecContext(ctx, schema); err != nil {
		t.Fatalf("create users table: %v", err)
	}

	if _, err := db.ExecContext(
		ctx,
		"TRUNCATE TABLE users RESTART IDENTITY",
	); err != nil {
		t.Fatalf("reset users table: %v", err)
	}

	return db
}
