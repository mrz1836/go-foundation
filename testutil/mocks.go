// Package testutil provides generic, domain-agnostic test helpers for services
// built on go-foundation: in-memory SQLite databases, ready-made test
// configurations, a programmable HTTP doer double, a log-recording slog handler,
// and a free-port helper.
//
// The database helpers import GORM and a SQLite driver. The HTTP doer double,
// the log recorder, and the free-port helper live in subpackages that import
// only the standard library: testutil/httpfake, testutil/logtest, and
// testutil/nettest. The names here are aliases of their types and forwarders to
// their functions, so a test that needs no database imports the subpackage and
// links neither.
//
// The heavier, testcontainers-backed PostgreSQL harness lives in the
// testutil/pgtest subpackage, so importing testutil does not pull the container
// runtime into a consumer's module graph.
package testutil

import (
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"github.com/mrz1836/go-foundation/config"
)

// environmentTest is the conventional environment name used by test configs.
const environmentTest = "test"

// NewTestDB creates an in-memory SQLite database connection for testing.
// The database is created fresh for each test and does not persist.
func NewTestDB(t testing.TB) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		// Defensive guard: opening an in-memory SQLite database does not fail in
		// practice, so this branch is intentionally left uncovered by tests.
		t.Fatalf("failed to create test db: %v", err)
	}

	return db
}

// NewTestConfig creates a generic test configuration backed by SQLite.
// Consuming services can override fields via functional options.
func NewTestConfig(opts ...ConfigOption) *config.Config {
	cfg := &config.Config{
		Environment: environmentTest,
		Application: config.ApplicationConfig{
			Name:        "foundation",
			Version:     environmentTest,
			Environment: environmentTest,
		},
		WriteDatabase: config.WriteDatabaseConfig{
			Driver:   "sqlite",
			Database: ":memory:",
		},
		ReadDatabase: config.ReadDatabaseConfig{
			Driver:   "sqlite",
			Database: ":memory:",
		},
	}

	for _, opt := range opts {
		opt(cfg)
	}

	return cfg
}

// ConfigOption is a functional option for configuring test config.
type ConfigOption func(*config.Config)

// WithEnvironment sets the environment in test config.
func WithEnvironment(env string) ConfigOption {
	return func(c *config.Config) {
		c.Environment = env
		c.Application.Environment = env
	}
}

// WithVersion sets the version in test config.
func WithVersion(version string) ConfigOption {
	return func(c *config.Config) {
		c.Application.Version = version
	}
}
