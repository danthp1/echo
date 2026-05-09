package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrUserNotFound is returned by GetUserByEmail when no user matches the query.
var ErrUserNotFound = errors.New("user not found")

// User represents a user record from the users table.
type User struct {
	ID           string
	Email        string
	Username     string
	PasswordHash string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// UserRepository defines the persistence operations for user accounts.
type UserRepository interface {
	// CreateUser inserts a new user with a pre-hashed password and returns the
	// generated UUID. Returns an error containing "duplicate" on unique constraint
	// violations (email or username).
	CreateUser(ctx context.Context, email, username, passwordHash string) (string, error)

	// GetUserByEmail retrieves a user by email address. Returns ErrUserNotFound
	// if no matching user exists.
	GetUserByEmail(ctx context.Context, email string) (*User, error)
}

// postgresUserRepository is the PostgreSQL implementation of UserRepository.
type postgresUserRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresUserRepository creates a new PostgreSQL-backed UserRepository.
func NewPostgresUserRepository(pool *pgxpool.Pool) UserRepository {
	return &postgresUserRepository{pool: pool}
}

// CreateUser inserts a new user row and returns the generated UUID primary key.
// Parameterized query (T-02-08: prevent SQL injection via $1, $2, $3 placeholders).
func (r *postgresUserRepository) CreateUser(ctx context.Context, email, username, passwordHash string) (string, error) {
	const query = `
		INSERT INTO users (email, username, password_hash)
		VALUES ($1, $2, $3)
		RETURNING id`

	var id string
	err := r.pool.QueryRow(ctx, query, email, username, passwordHash).Scan(&id)
	if err != nil {
		return "", err
	}
	return id, nil
}

// GetUserByEmail retrieves the user with the given email address.
// Returns ErrUserNotFound if the email does not match any row.
// Parameterized query (T-02-08: prevent SQL injection via $1 placeholder).
func (r *postgresUserRepository) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	const query = `
		SELECT id, email, username, password_hash, created_at, updated_at
		FROM users
		WHERE email = $1`

	u := &User{}
	err := r.pool.QueryRow(ctx, query, email).Scan(
		&u.ID,
		&u.Email,
		&u.Username,
		&u.PasswordHash,
		&u.CreatedAt,
		&u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return u, nil
}
