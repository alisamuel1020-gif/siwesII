package main

import (
	"net/url"
	"strings"
	"testing"
	"time"
)

func validTestConfig() PoolConfig {
	cfg := DefaultPoolConfig()
	cfg.Password = "test-password"
	return cfg
}

func TestDefaultPoolConfig(t *testing.T) {
	cfg := DefaultPoolConfig()

	if cfg.MaxOpenConns != 25 {
		t.Errorf("MaxOpenConns = %d, want 25", cfg.MaxOpenConns)
	}

	if cfg.MaxIdleConns != 10 {
		t.Errorf("MaxIdleConns = %d, want 10", cfg.MaxIdleConns)
	}

	if cfg.ConnMaxLifetime != 30*time.Minute {
		t.Errorf("ConnMaxLifetime = %v, want 30m", cfg.ConnMaxLifetime)
	}

	if cfg.ConnMaxIdleTime != 5*time.Minute {
		t.Errorf("ConnMaxIdleTime = %v, want 5m", cfg.ConnMaxIdleTime)
	}
}

func TestPoolConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*PoolConfig)
		wantErr string
	}{
		{
			name: "valid configuration",
		},
		{
			name: "missing host",
			modify: func(cfg *PoolConfig) {
				cfg.Host = ""
			},
			wantErr: "database host is required",
		},
		{
			name: "invalid port",
			modify: func(cfg *PoolConfig) {
				cfg.Port = "abc"
			},
			wantErr: "database port must be a number",
		},
		{
			name: "port out of range",
			modify: func(cfg *PoolConfig) {
				cfg.Port = "70000"
			},
			wantErr: "database port must be between 1 and 65535",
		},
		{
			name: "missing user",
			modify: func(cfg *PoolConfig) {
				cfg.User = ""
			},
			wantErr: "database user is required",
		},
		{
			name: "missing password",
			modify: func(cfg *PoolConfig) {
				cfg.Password = ""
			},
			wantErr: "DB_PASSWORD is required",
		},
		{
			name: "missing database",
			modify: func(cfg *PoolConfig) {
				cfg.Database = ""
			},
			wantErr: "database name is required",
		},
		{
			name: "zero maximum open connections",
			modify: func(cfg *PoolConfig) {
				cfg.MaxOpenConns = 0
			},
			wantErr: "maximum open connections must be greater than zero",
		},
		{
			name: "negative maximum idle connections",
			modify: func(cfg *PoolConfig) {
				cfg.MaxIdleConns = -1
			},
			wantErr: "maximum idle connections cannot be negative",
		},
		{
			name: "idle connections exceed open connections",
			modify: func(cfg *PoolConfig) {
				cfg.MaxIdleConns = 30
			},
			wantErr: "maximum idle connections cannot exceed maximum open connections",
		},
		{
			name: "non-positive connection lifetime",
			modify: func(cfg *PoolConfig) {
				cfg.ConnMaxLifetime = 0
			},
			wantErr: "connection maximum lifetime must be positive",
		},
		{
			name: "non-positive idle time",
			modify: func(cfg *PoolConfig) {
				cfg.ConnMaxIdleTime = 0
			},
			wantErr: "connection maximum idle time must be positive",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validTestConfig()

			if tt.modify != nil {
				tt.modify(&cfg)
			}

			err := cfg.Validate()

			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("Validate() returned unexpected error: %v", err)
				}
				return
			}

			if err == nil {
				t.Fatalf("Validate() expected error containing %q", tt.wantErr)
			}

			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("error = %q, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}

func TestBuildDSN(t *testing.T) {
	cfg := validTestConfig()
	cfg.User = "test-user"
	cfg.Password = "p@ss:/word?#"
	cfg.Database = "employee_management"

	dsn := buildDSN(cfg)

	parsed, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("url.Parse() error = %v", err)
	}

	password, ok := parsed.User.Password()
	if !ok {
		t.Fatal("DSN does not contain a password")
	}

	if password != cfg.Password {
		t.Errorf("password = %q, want %q", password, cfg.Password)
	}

	if parsed.User.Username() != cfg.User {
		t.Errorf("username = %q, want %q", parsed.User.Username(), cfg.User)
	}

	if parsed.Host != "localhost:5432" {
		t.Errorf("host = %q, want localhost:5432", parsed.Host)
	}

	if parsed.Path != "/employee_management" {
		t.Errorf("path = %q, want /employee_management", parsed.Path)
	}

	if parsed.Query().Get("sslmode") != cfg.SSLMode {
		t.Errorf("sslmode = %q, want %q", parsed.Query().Get("sslmode"), cfg.SSLMode)
	}
}

func TestLoadPoolConfig(t *testing.T) {
	t.Setenv("DB_HOST", "127.0.0.1")
	t.Setenv("DB_PORT", "5433")
	t.Setenv("DB_USER", "test-user")
	t.Setenv("DB_PASSWORD", "test-password")
	t.Setenv("DB_NAME", "test-database")
	t.Setenv("DB_SSLMODE", "disable")
	t.Setenv("DB_MAX_OPEN_CONNS", "20")
	t.Setenv("DB_MAX_IDLE_CONNS", "8")
	t.Setenv("DB_CONN_MAX_LIFETIME", "45m")
	t.Setenv("DB_CONN_MAX_IDLE_TIME", "3m")

	cfg, err := LoadPoolConfig()
	if err != nil {
		t.Fatalf("LoadPoolConfig() error = %v", err)
	}

	if cfg.Host != "127.0.0.1" {
		t.Errorf("Host = %q, want 127.0.0.1", cfg.Host)
	}

	if cfg.Port != "5433" {
		t.Errorf("Port = %q, want 5433", cfg.Port)
	}

	if cfg.MaxOpenConns != 20 {
		t.Errorf("MaxOpenConns = %d, want 20", cfg.MaxOpenConns)
	}

	if cfg.MaxIdleConns != 8 {
		t.Errorf("MaxIdleConns = %d, want 8", cfg.MaxIdleConns)
	}

	if cfg.ConnMaxLifetime != 45*time.Minute {
		t.Errorf("ConnMaxLifetime = %v, want 45m", cfg.ConnMaxLifetime)
	}

	if cfg.ConnMaxIdleTime != 3*time.Minute {
		t.Errorf("ConnMaxIdleTime = %v, want 3m", cfg.ConnMaxIdleTime)
	}
}

func TestLoadPoolConfigRejectsInvalidInteger(t *testing.T) {
	t.Setenv("DB_PASSWORD", "test-password")
	t.Setenv("DB_MAX_OPEN_CONNS", "not-a-number")

	_, err := LoadPoolConfig()
	if err == nil {
		t.Fatal("LoadPoolConfig() expected an error for invalid integer")
	}

	if !strings.Contains(err.Error(), "DB_MAX_OPEN_CONNS must be an integer") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestLoadPoolConfigRejectsInvalidDuration(t *testing.T) {
	t.Setenv("DB_PASSWORD", "test-password")
	t.Setenv("DB_CONN_MAX_LIFETIME", "not-a-duration")

	_, err := LoadPoolConfig()
	if err == nil {
		t.Fatal("LoadPoolConfig() expected an error for invalid duration")
	}

	if !strings.Contains(err.Error(), "DB_CONN_MAX_LIFETIME must be a valid duration") {
		t.Errorf("unexpected error: %v", err)
	}
}
