package main

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
)

func setupMigrationTest(t *testing.T) (*sql.DB, *migrate.Migrate) {
	t.Helper()

	db, _ := startPostgresContainer(t)

	migration, err := NewMigrator(db, "migrations")
	if err != nil {
		t.Fatalf("create migration engine: %v", err)
	}

	t.Cleanup(func() {
		if err := CloseMigrator(migration); err != nil {
			t.Errorf("close migration engine: %v", err)
		}
	})

	return db, migration
}

func migrationTestContext(t *testing.T) (context.Context, context.CancelFunc) {
	t.Helper()

	return context.WithTimeout(context.Background(), 15*time.Second)
}

func columnExists(t *testing.T, db *sql.DB, column string) bool {
	t.Helper()

	ctx, cancel := migrationTestContext(t)
	defer cancel()

	var exists bool

	err := db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM information_schema.columns
			WHERE table_schema = 'public'
			  AND table_name = 'users'
			  AND column_name = $1
		)
	`, column).Scan(&exists)
	if err != nil {
		t.Fatalf("check column %q: %v", column, err)
	}

	return exists
}

func TestMigrationInitialState(t *testing.T) {
	_, migration := setupMigrationTest(t)

	version, dirty, err := CurrentMigrationVersion(migration)
	if err != nil {
		t.Fatalf("read initial migration version: %v", err)
	}

	if version != 0 {
		t.Fatalf("expected initial version 0, got %d", version)
	}

	if dirty {
		t.Fatal("expected initial migration state to be clean")
	}
}

func TestApplyMigrationsAndVerifySchema(t *testing.T) {
	db, migration := setupMigrationTest(t)

	if err := ApplyMigrations(migration); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	version, dirty, err := CurrentMigrationVersion(migration)
	if err != nil {
		t.Fatalf("read migration version: %v", err)
	}

	if version != 3 || dirty {
		t.Fatalf(
			"expected version 3 and clean state; got version=%d dirty=%t",
			version,
			dirty,
		)
	}

	expectedColumns := []string{
		"id",
		"name",
		"created_at",
		"email",
		"phone_number",
	}

	for _, column := range expectedColumns {
		if !columnExists(t, db, column) {
			t.Errorf("expected users.%s column to exist", column)
		}
	}

	ctx, cancel := migrationTestContext(t)
	defer cancel()

	var uniqueEmailIndex bool

	err = db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM pg_indexes
			WHERE schemaname = 'public'
			  AND tablename = 'users'
			  AND indexname = 'users_email_key'
		)
	`).Scan(&uniqueEmailIndex)
	if err != nil {
		t.Fatalf("verify unique email index: %v", err)
	}

	if !uniqueEmailIndex {
		t.Fatal("expected unique email index to exist")
	}

	var recordedVersion uint
	var recordedDirty bool

	err = db.QueryRowContext(ctx, `
		SELECT version, dirty
		FROM schema_migrations
	`).Scan(&recordedVersion, &recordedDirty)
	if err != nil {
		t.Fatalf("read migration metadata: %v", err)
	}

	if recordedVersion != 3 || recordedDirty {
		t.Fatalf(
			"unexpected migration metadata: version=%d dirty=%t",
			recordedVersion,
			recordedDirty,
		)
	}
}

func TestRepeatedUpMigrations(t *testing.T) {
	_, migration := setupMigrationTest(t)

	if err := ApplyMigrations(migration); err != nil {
		t.Fatalf("first migration: %v", err)
	}

	if err := ApplyMigrations(migration); err != nil {
		t.Fatalf("repeated migration: %v", err)
	}

	version, dirty, err := CurrentMigrationVersion(migration)
	if err != nil {
		t.Fatalf("read migration version: %v", err)
	}

	if version != 3 || dirty {
		t.Fatalf(
			"expected version 3 and clean state; got version=%d dirty=%t",
			version,
			dirty,
		)
	}
}

func TestRollbackAndReapplyMigration(t *testing.T) {
	db, migration := setupMigrationTest(t)

	if err := ApplyMigrations(migration); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	if err := migration.Steps(-1); err != nil {
		t.Fatalf("rollback one migration: %v", err)
	}

	version, dirty, err := CurrentMigrationVersion(migration)
	if err != nil {
		t.Fatalf("read version after rollback: %v", err)
	}

	if version != 2 || dirty {
		t.Fatalf(
			"expected version 2 and clean state; got version=%d dirty=%t",
			version,
			dirty,
		)
	}

	if columnExists(t, db, "phone_number") {
		t.Fatal("phone_number column should not exist after rollback")
	}

	if err := ApplyMigrations(migration); err != nil {
		t.Fatalf("reapply migration: %v", err)
	}

	version, dirty, err = CurrentMigrationVersion(migration)
	if err != nil {
		t.Fatalf("read final migration version: %v", err)
	}

	if version != 3 || dirty {
		t.Fatalf(
			"expected version 3 and clean state; got version=%d dirty=%t",
			version,
			dirty,
		)
	}

	if !columnExists(t, db, "phone_number") {
		t.Fatal("phone_number column should exist after reapplying migration")
	}
}

func TestDirtyMigrationState(t *testing.T) {
	db, migration := setupMigrationTest(t)

	if err := ApplyMigrations(migration); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	ctx, cancel := migrationTestContext(t)
	defer cancel()

	_, err := db.ExecContext(ctx, `
                UPDATE schema_migrations
                SET dirty = TRUE
        `)
	if err != nil {
		t.Fatalf("simulate dirty migration state: %v", err)
	}

	version, dirty, err := CurrentMigrationVersion(migration)
	if err != nil {
		t.Fatalf("read dirty migration state: %v", err)
	}

	if version != 3 || !dirty {
		t.Fatalf(
			"expected version 3 and dirty state; got version=%d dirty=%t",
			version,
			dirty,
		)
	}

	err = ApplyMigrations(migration)

	var dirtyErr migrate.ErrDirty
	if !errors.As(err, &dirtyErr) {
		t.Fatalf("expected migrate.ErrDirty, got %v", err)
	}

	if dirtyErr.Version != 3 {
		t.Fatalf("expected dirty version 3, got %d", dirtyErr.Version)
	}
}
