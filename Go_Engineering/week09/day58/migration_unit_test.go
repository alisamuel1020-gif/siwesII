package main

import (
	"database/sql"
	"testing"
)

func TestNewMigratorRejectsNilDatabase(t *testing.T) {
	_, err := NewMigrator(nil, "migrations")
	if err == nil {
		t.Fatal("expected an error for a nil database")
	}
}

func TestNewMigratorRejectsEmptyMigrationPath(t *testing.T) {
	db, err := sql.Open("pgx", "")
	if err != nil {
		t.Fatalf("open database handle: %v", err)
	}
	defer db.Close()

	_, err = NewMigrator(db, "")
	if err == nil {
		t.Fatal("expected an error for an empty migration path")
	}
}

func TestApplyMigrationsRejectsNilMigrator(t *testing.T) {
	if err := ApplyMigrations(nil); err == nil {
		t.Fatal("expected an error for a nil migration engine")
	}
}

func TestCurrentMigrationVersionRejectsNilMigrator(t *testing.T) {
	_, _, err := CurrentMigrationVersion(nil)
	if err == nil {
		t.Fatal("expected an error for a nil migration engine")
	}
}

func TestCloseMigratorAcceptsNilMigrator(t *testing.T) {
	if err := CloseMigrator(nil); err != nil {
		t.Fatalf("expected nil when closing a nil migration engine, got %v", err)
	}
}
