package main

import (
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func NewMigrator(db *sql.DB, migrationPath string) (*migrate.Migrate, error) {
	if db == nil {
		return nil, errors.New("database connection is required")
	}

	if migrationPath == "" {
		return nil, errors.New("migration path is required")
	}

	absolutePath, err := filepath.Abs(migrationPath)
	if err != nil {
		return nil, fmt.Errorf("resolve migration path: %w", err)
	}

	sourceURL := (&url.URL{
		Scheme: "file",
		Path:   filepath.ToSlash(absolutePath),
	}).String()

	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		return nil, fmt.Errorf("create postgres migration driver: %w", err)
	}

	migration, err := migrate.NewWithDatabaseInstance(
		sourceURL,
		"postgres",
		driver,
	)
	if err != nil {
		_ = driver.Close()
		return nil, fmt.Errorf("create migration engine: %w", err)
	}

	return migration, nil
}

func ApplyMigrations(migration *migrate.Migrate) error {
	if migration == nil {
		return errors.New("migration engine is required")
	}

	if err := migration.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("apply migrations: %w", err)
	}

	return nil
}

func CurrentMigrationVersion(migration *migrate.Migrate) (uint, bool, error) {
	if migration == nil {
		return 0, false, errors.New("migration engine is required")
	}

	version, dirty, err := migration.Version()
	if err != nil {
		if errors.Is(err, migrate.ErrNilVersion) {
			return 0, false, nil
		}

		return 0, false, fmt.Errorf("read migration version: %w", err)
	}

	return version, dirty, nil
}

func CloseMigrator(migration *migrate.Migrate) error {
	if migration == nil {
		return nil
	}

	sourceErr, databaseErr := migration.Close()
	return errors.Join(sourceErr, databaseErr)
}
