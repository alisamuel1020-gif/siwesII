package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
)

func run(ctx context.Context) error {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return errors.New("DATABASE_URL environment variable is required")
	}

	migrationPath := os.Getenv("MIGRATIONS_PATH")
	if migrationPath == "" {
		migrationPath = "migrations"
	}

	db, err := OpenDatabase(ctx, databaseURL)
	if err != nil {
		return err
	}

	migration, err := NewMigrator(db, migrationPath)
	if err != nil {
		_ = db.Close()
		return err
	}

	defer func() {
		if err := CloseMigrator(migration); err != nil {
			log.Printf("close migration resources: %v", err)
		}
	}()

	fmt.Println("Applying database migrations...")

	if err := ApplyMigrations(migration); err != nil {
		return err
	}

	version, dirty, err := CurrentMigrationVersion(migration)
	if err != nil {
		return err
	}

	if dirty {
		return fmt.Errorf("database migration state is dirty at version %d", version)
	}

	fmt.Println("Database migrations completed successfully.")
	fmt.Printf("Current schema version: %d\n", version)
	fmt.Printf("Dirty state: %t\n", dirty)

	return nil
}

func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
