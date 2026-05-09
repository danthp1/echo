//go:build integration

package repository_test

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/dthoesen/reddit-clone/services/auth/internal/repository"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"io/fs"
)

var testPool *pgxpool.Pool

func TestMain(m *testing.M) {
	ctx := context.Background()

	pgContainer, err := postgres.Run(ctx,
		"postgres:17-bookworm",
		postgres.WithDatabase("auth_db"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("postgres"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		log.Fatalf("failed to start postgres container: %v", err)
	}
	defer func() {
		if err := testcontainers.TerminateContainer(pgContainer); err != nil {
			log.Printf("failed to terminate container: %v", err)
		}
	}()

	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		log.Fatalf("failed to get connection string: %v", err)
	}

	// Locate migrations directory relative to this test file
	_, thisFile, _, _ := runtime.Caller(0)
	migrationsDir := filepath.Join(filepath.Dir(thisFile), "..", "..", "migrations")
	migrationsFS := os.DirFS(migrationsDir)

	// Run migrations via iofs + golang-migrate pgx/v5 driver
	d, err := iofs.New(migrationsFS.(fs.ReadDirFS), ".")
	if err != nil {
		log.Fatalf("failed to create migration source: %v", err)
	}
	// Convert postgres:// to pgx5:// for the pgx/v5 driver
	pgx5ConnStr := "pgx5" + connStr[len("postgres"):]
	migrator, err := migrate.NewWithSourceInstance("iofs", d, pgx5ConnStr)
	if err != nil {
		log.Fatalf("failed to create migrator: %v", err)
	}
	if err := migrator.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatalf("failed to run migrations: %v", err)
	}

	// Create pgxpool for tests
	testPool, err = pgxpool.New(ctx, connStr)
	if err != nil {
		log.Fatalf("failed to create pgxpool: %v", err)
	}
	defer testPool.Close()

	os.Exit(m.Run())
}

func TestCreateUser_Success(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewPostgresUserRepository(testPool)

	userID, err := repo.CreateUser(ctx, "test@example.com", "testuser", "$2a$12$fakehashfortest")
	require.NoError(t, err)
	assert.NotEmpty(t, userID)
}

func TestCreateUser_DuplicateEmail(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewPostgresUserRepository(testPool)

	_, err := repo.CreateUser(ctx, "dup@example.com", "dupuser1", "$2a$12$fakehash1")
	require.NoError(t, err)

	_, err = repo.CreateUser(ctx, "dup@example.com", "dupuser2", "$2a$12$fakehash2")
	require.Error(t, err, "expected duplicate email error")
}

func TestGetUserByEmail_Found(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewPostgresUserRepository(testPool)

	const email = "found@example.com"
	_, err := repo.CreateUser(ctx, email, "founduser", "$2a$12$fakehashfound")
	require.NoError(t, err)

	user, err := repo.GetUserByEmail(ctx, email)
	require.NoError(t, err)
	assert.NotNil(t, user)
	assert.Equal(t, email, user.Email)
	assert.Equal(t, "founduser", user.Username)
	assert.NotEmpty(t, user.ID)
}

func TestGetUserByEmail_NotFound(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewPostgresUserRepository(testPool)

	user, err := repo.GetUserByEmail(ctx, "nonexistent@example.com")
	assert.Nil(t, user)
	assert.ErrorIs(t, err, repository.ErrUserNotFound)
}
