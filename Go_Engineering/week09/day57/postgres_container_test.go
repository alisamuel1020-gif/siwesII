package integration

import (
	"context"
	"testing"
	"time"
)

func TestPostgresContainerStartsSuccessfully(t *testing.T) {
	db, container := startPostgresContainer(t)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var databaseName, username, serverVersion string

	err := db.QueryRowContext(
		ctx,
		"SELECT current_database(), current_user, version()",
	).Scan(&databaseName, &username, &serverVersion)
	if err != nil {
		t.Fatalf("query PostgreSQL container: %v", err)
	}

	if databaseName != testDatabase {
		t.Errorf("expected database %q, got %q", testDatabase, databaseName)
	}

	if username != testDatabaseUser {
		t.Errorf("expected user %q, got %q", testDatabaseUser, username)
	}

	if serverVersion == "" {
		t.Error("expected PostgreSQL server version, got empty string")
	}

	state, err := container.State(ctx)
	if err != nil {
		t.Fatalf("inspect PostgreSQL container state: %v", err)
	}

	if !state.Running {
		t.Error("expected PostgreSQL container to be running")
	}

	t.Logf("Database: %s", databaseName)
	t.Logf("User: %s", username)
	t.Logf("PostgreSQL: %s", serverVersion)
	t.Logf("Container ID: %s", container.GetContainerID())
}
