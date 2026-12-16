package main

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type PoolConfig struct {
	Host            string
	Port            string
	User            string
	Password        string
	Database        string
	SSLMode         string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}

func DefaultPoolConfig() PoolConfig {
	return PoolConfig{
		Host:            "localhost",
		Port:            "5432",
		User:            "app_user",
		Database:        "employee_management",
		SSLMode:         "disable",
		MaxOpenConns:    25,
		MaxIdleConns:    10,
		ConnMaxLifetime: 30 * time.Minute,
		ConnMaxIdleTime: 5 * time.Minute,
	}
}

func LoadPoolConfig() (PoolConfig, error) {
	cfg := DefaultPoolConfig()

	cfg.Host = envOrDefault("DB_HOST", cfg.Host)
	cfg.Port = envOrDefault("DB_PORT", cfg.Port)
	cfg.User = envOrDefault("DB_USER", cfg.User)
	cfg.Password = os.Getenv("DB_PASSWORD")
	cfg.Database = envOrDefault("DB_NAME", cfg.Database)
	cfg.SSLMode = envOrDefault("DB_SSLMODE", cfg.SSLMode)

	var err error

	cfg.MaxOpenConns, err = envInt("DB_MAX_OPEN_CONNS", cfg.MaxOpenConns)
	if err != nil {
		return PoolConfig{}, err
	}

	cfg.MaxIdleConns, err = envInt("DB_MAX_IDLE_CONNS", cfg.MaxIdleConns)
	if err != nil {
		return PoolConfig{}, err
	}

	cfg.ConnMaxLifetime, err = envDuration(
		"DB_CONN_MAX_LIFETIME",
		cfg.ConnMaxLifetime,
	)
	if err != nil {
		return PoolConfig{}, err
	}

	cfg.ConnMaxIdleTime, err = envDuration(
		"DB_CONN_MAX_IDLE_TIME",
		cfg.ConnMaxIdleTime,
	)
	if err != nil {
		return PoolConfig{}, err
	}

	if err := cfg.Validate(); err != nil {
		return PoolConfig{}, err
	}

	return cfg, nil
}

func (cfg PoolConfig) Validate() error {
	if cfg.Host == "" {
		return fmt.Errorf("database host is required")
	}

	if _, err := strconv.Atoi(cfg.Port); err != nil {
		return fmt.Errorf("database port must be a number: %w", err)
	}

	port, _ := strconv.Atoi(cfg.Port)
	if port < 1 || port > 65535 {
		return fmt.Errorf("database port must be between 1 and 65535")
	}

	if cfg.User == "" {
		return fmt.Errorf("database user is required")
	}

	if cfg.Password == "" {
		return fmt.Errorf("DB_PASSWORD is required")
	}

	if cfg.Database == "" {
		return fmt.Errorf("database name is required")
	}

	if cfg.MaxOpenConns <= 0 {
		return fmt.Errorf("maximum open connections must be greater than zero")
	}

	if cfg.MaxIdleConns < 0 {
		return fmt.Errorf("maximum idle connections cannot be negative")
	}

	if cfg.MaxIdleConns > cfg.MaxOpenConns {
		return fmt.Errorf("maximum idle connections cannot exceed maximum open connections")
	}

	if cfg.ConnMaxLifetime <= 0 {
		return fmt.Errorf("connection maximum lifetime must be positive")
	}

	if cfg.ConnMaxIdleTime <= 0 {
		return fmt.Errorf("connection maximum idle time must be positive")
	}

	return nil
}

func OpenPool(ctx context.Context, cfg PoolConfig) (*sql.DB, error) {
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid pool configuration: %w", err)
	}

	dsn := buildDSN(cfg)

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database pool: %w", err)
	}

	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	db.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return db, nil
}

func buildDSN(cfg PoolConfig) string {
	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.User, cfg.Password),
		Host:   net.JoinHostPort(cfg.Host, cfg.Port),
		Path:   "/" + cfg.Database,
	}

	query := u.Query()
	query.Set("sslmode", cfg.SSLMode)
	u.RawQuery = query.Encode()

	return u.String()
}

func envOrDefault(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func envInt(key string, fallback int) (int, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer: %w", key, err)
	}

	return parsed, nil
}

func envDuration(key string, fallback time.Duration) (time.Duration, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}

	parsed, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be a valid duration: %w", key, err)
	}

	return parsed, nil
}
