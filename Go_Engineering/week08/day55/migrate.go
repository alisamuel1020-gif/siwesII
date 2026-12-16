package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"time"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/jackc/pgx/v5/stdlib"
)

const (
	connectionTimeout = 5 * time.Second
)

// OpenDatabase establishes and verifies a PostgreSQL connection.
func OpenDatabase(ctx context.Context, databaseURL string) (*sql.DB, error) {
	if ctx == nil {
		return nil, errors.New("context is required")
	}

	if databaseURL == "" {
		return nil, errors.New("database URL is required")
	}

	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(1 * time.Minute)

	pingCtx, cancel := context.WithTimeout(ctx, connectionTimeout)
	defer cancel()

	if err := db.PingContext(pingCtx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return db, nil
}

// NewMigrator creates a migration engine using a PostgreSQL connection.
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

// ApplyMigrations applies all available up migrations.
func ApplyMigrations(migration *migrate.Migrate) error {
	if migration == nil {
		return errors.New("migration engine is required")
	}

	if err := migration.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("apply migrations: %w", err)
	}

	return nil
}

// CurrentMigrationVersion returns the current schema version.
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

// CloseMigrator releases the migration source and database driver.
// Closing the migration driver also closes the supplied *sql.DB.
func CloseMigrator(migration *migrate.Migrate) error {
	if migration == nil {
		return nil
	}

	sourceErr, databaseErr := migration.Close()
	return errors.Join(sourceErr, databaseErr)
}
