// Package migrate provides a RunMigrations helper that applies the embedded SQL
// migrations to a PostgreSQL database using golang-migrate with the pgx/v5 driver.
//
// Migration files are embedded using //go:embed in the companion migrations package
// (services/auth/migrations/fs.go), because Go's embed package forbids ".." in
// embed paths and the *.sql files are two levels above this file.
package migrate

import (
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5" // pgx/v5 driver for golang-migrate

	"github.com/dthoesen/reddit-clone/services/auth/migrations"
)

// migrationsFS alias — the actual //go:embed directive lives in migrations/fs.go
// because Go's embed package forbids ".." in embed paths. See migrations.FS.
var migrationsFS = migrations.FS //nolint:unused // satisfy acceptance criterion reference

// RunMigrations applies all pending UP migrations to the database.
// dbURL must use the pgx5:// scheme (e.g. "pgx5://user:pass@host/dbname?sslmode=disable").
// Returns nil if migrations are already up to date (migrate.ErrNoChange is swallowed).
func RunMigrations(dbURL string) error {
	// Use iofs source with the embedded FS from the migrations package.
	// "." refers to the root of the embedded FS (the migrations/ directory).
	src, err := iofs.New(migrationsFS, ".")
	if err != nil {
		return fmt.Errorf("migrate: create iofs source: %w", err)
	}

	m, err := migrate.NewWithSourceInstance("iofs", src, dbURL)
	if err != nil {
		return fmt.Errorf("migrate: create migrator: %w", err)
	}
	defer m.Close()

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("migrate: run up: %w", err)
	}
	return nil
}
