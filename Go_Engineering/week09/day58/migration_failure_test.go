package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFailedMigrationLeavesDatabaseDirty(t *testing.T) {
	db, _ := startPostgresContainer(t)

	migrationDir := t.TempDir()
	migrationFile := filepath.Join(migrationDir, "000001_force_failure.up.sql")

	invalidSQL := []byte("THIS IS NOT VALID SQL;")
	if err := os.WriteFile(migrationFile, invalidSQL, 0600); err != nil {
		t.Fatalf("write invalid migration: %v", err)
	}

	migration, err := NewMigrator(db, migrationDir)
	if err != nil {
		t.Fatalf("create migration engine: %v", err)
	}

	t.Cleanup(func() {
		if err := CloseMigrator(migration); err != nil {
			t.Errorf("close migration engine: %v", err)
		}
	})

	if err := ApplyMigrations(migration); err == nil {
		t.Fatal("expected invalid migration to fail")
	}

	version, dirty, err := CurrentMigrationVersion(migration)
	if err != nil {
		t.Fatalf("read migration state after failure: %v", err)
	}

	if version != 1 || !dirty {
		t.Fatalf(
			"expected failed migration to leave version 1 dirty; got version=%d dirty=%t",
			version,
			dirty,
		)
	}
}
