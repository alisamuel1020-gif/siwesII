package main

import (
	"context"
	"database/sql"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOpenDatabaseRejectsInvalidInput(t *testing.T) {
	t.Run("nil context", func(t *testing.T) {
		db, err := OpenDatabase(nil, "postgres://invalid")
		if err == nil {
			t.Fatal("expected an error for nil context")
		}
		if db != nil {
			t.Fatal("expected nil database")
		}
	})

	t.Run("missing database URL", func(t *testing.T) {
		db, err := OpenDatabase(context.Background(), "")
		if err == nil {
			t.Fatal("expected an error for an empty database URL")
		}
		if db != nil {
			t.Fatal("expected nil database")
		}
	})

	t.Run("unreachable database", func(t *testing.T) {
		db, err := OpenDatabase(
			context.Background(),
			"postgres://invalid:invalid@127.0.0.1:1/invalid?sslmode=disable",
		)
		if err == nil {
			if db != nil {
				_ = db.Close()
			}
			t.Fatal("expected a connection error")
		}
		if db != nil {
			t.Fatal("expected nil database")
		}
	})
}

func TestNewMigratorRejectsInvalidInput(t *testing.T) {
	t.Run("nil database", func(t *testing.T) {
		migration, err := NewMigrator(nil, "migrations")
		if err == nil {
			t.Fatal("expected an error for nil database")
		}
		if migration != nil {
			t.Fatal("expected nil migration engine")
		}
	})

	t.Run("empty migration path", func(t *testing.T) {
		db, err := sql.Open(
			"pgx",
			"postgres://invalid:invalid@127.0.0.1:1/invalid?sslmode=disable",
		)
		if err != nil {
			t.Fatalf("create database handle: %v", err)
		}
		defer db.Close()

		migration, err := NewMigrator(db, "")
		if err == nil {
			t.Fatal("expected an error for an empty migration path")
		}
		if migration != nil {
			t.Fatal("expected nil migration engine")
		}
	})
}

func TestMigrationHelpersRejectNil(t *testing.T) {
	if err := ApplyMigrations(nil); err == nil {
		t.Fatal("ApplyMigrations should reject nil")
	}

	version, dirty, err := CurrentMigrationVersion(nil)
	if err == nil {
		t.Fatal("CurrentMigrationVersion should reject nil")
	}
	if version != 0 || dirty {
		t.Fatalf("unexpected result: version=%d dirty=%t", version, dirty)
	}

	if err := CloseMigrator(nil); err != nil {
		t.Fatalf("CloseMigrator(nil) returned an error: %v", err)
	}
}

func TestMigrationLifecycle(t *testing.T) {
	databaseURL := strings.TrimSpace(os.Getenv("TEST_DATABASE_URL"))
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping PostgreSQL integration test")
	}

	parsedURL, err := url.Parse(databaseURL)
	if err != nil {
		t.Fatalf("parse test database URL: %v", err)
	}

	if filepath.Base(parsedURL.Path) != "day55_test_db" {
		t.Fatalf(
			"refusing to run destructive migration test against database %q; expected day55_test_db",
			parsedURL.Path,
		)
	}

	if parsedURL.Hostname() != "127.0.0.1" || parsedURL.Port() != "5434" {
		t.Fatalf(
			"refusing to run destructive migration test against %q; expected local PostgreSQL at 127.0.0.1:5434",
			parsedURL.Host,
		)
	}

	db, err := OpenDatabase(context.Background(), databaseURL)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}

	// This test owns day55_test_db and resets only its migration tables.
	if _, err := db.Exec(`DROP TABLE IF EXISTS users CASCADE`); err != nil {
		_ = db.Close()
		t.Fatalf("drop users table: %v", err)
	}

	if _, err := db.Exec(`DROP TABLE IF EXISTS schema_migrations CASCADE`); err != nil {
		_ = db.Close()
		t.Fatalf("drop migration metadata table: %v", err)
	}

	migration, err := NewMigrator(db, "migrations")
	if err != nil {
		_ = db.Close()
		t.Fatalf("create migration engine: %v", err)
	}

	defer func() {
		if err := CloseMigrator(migration); err != nil {
			t.Errorf("close migration engine: %v", err)
		}
	}()

	t.Run("initial version", func(t *testing.T) {
		version, dirty, err := CurrentMigrationVersion(migration)
		if err != nil {
			t.Fatalf("read initial version: %v", err)
		}
		if version != 0 || dirty {
			t.Fatalf("expected version 0 and clean state; got version=%d dirty=%t", version, dirty)
		}
	})

	t.Run("apply all migrations", func(t *testing.T) {
		if err := ApplyMigrations(migration); err != nil {
			t.Fatalf("apply migrations: %v", err)
		}

		version, dirty, err := CurrentMigrationVersion(migration)
		if err != nil {
			t.Fatalf("read version: %v", err)
		}
		if version != 3 || dirty {
			t.Fatalf("expected version 3 and clean state; got version=%d dirty=%t", version, dirty)
		}

		var phoneNumberExists bool
		err = db.QueryRow(`
			SELECT EXISTS (
				SELECT 1
				FROM information_schema.columns
				WHERE table_schema = 'public'
				  AND table_name = 'users'
				  AND column_name = 'phone_number'
			)
		`).Scan(&phoneNumberExists)
		if err != nil {
			t.Fatalf("check phone_number column: %v", err)
		}
		if !phoneNumberExists {
			t.Fatal("phone_number column was not created")
		}
	})

	t.Run("repeated up migration", func(t *testing.T) {
		if err := ApplyMigrations(migration); err != nil {
			t.Fatalf("repeated migration should be harmless: %v", err)
		}

		version, dirty, err := CurrentMigrationVersion(migration)
		if err != nil {
			t.Fatalf("read version: %v", err)
		}
		if version != 3 || dirty {
			t.Fatalf("expected version 3 and clean state; got version=%d dirty=%t", version, dirty)
		}
	})

	t.Run("rollback one migration", func(t *testing.T) {
		if err := migration.Steps(-1); err != nil {
			t.Fatalf("rollback one migration: %v", err)
		}

		version, dirty, err := CurrentMigrationVersion(migration)
		if err != nil {
			t.Fatalf("read version after rollback: %v", err)
		}
		if version != 2 || dirty {
			t.Fatalf("expected version 2 and clean state; got version=%d dirty=%t", version, dirty)
		}

		var phoneNumberExists bool
		err = db.QueryRow(`
			SELECT EXISTS (
				SELECT 1
				FROM information_schema.columns
				WHERE table_schema = 'public'
				  AND table_name = 'users'
				  AND column_name = 'phone_number'
			)
		`).Scan(&phoneNumberExists)
		if err != nil {
			t.Fatalf("check rolled-back column: %v", err)
		}
		if phoneNumberExists {
			t.Fatal("phone_number column still exists after rollback")
		}
	})

	t.Run("reapply rolled-back migration", func(t *testing.T) {
		if err := ApplyMigrations(migration); err != nil {
			t.Fatalf("reapply migration: %v", err)
		}

		version, dirty, err := CurrentMigrationVersion(migration)
		if err != nil {
			t.Fatalf("read final version: %v", err)
		}
		if version != 3 || dirty {
			t.Fatalf("expected version 3 and clean state; got version=%d dirty=%t", version, dirty)
		}
	})
}
