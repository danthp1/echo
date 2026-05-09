package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrPostNotFound is returned when no post matches the query.
var ErrPostNotFound = errors.New("post not found")

// Post represents a post record from the posts table.
type Post struct {
	ID          string
	CommunityID string
	AuthorID    string
	Title       string
	Body        *string    // nil for non-text posts
	URL         *string    // nil for non-link posts
	PostType    string     // "text", "link", "image"
	Upvotes     int
	Downvotes   int
	Score       int
	HotScore    float64
	IsDeleted   bool
	EditedAt    *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// PostRepository defines the persistence operations for posts.
type PostRepository interface {
	// CreatePost inserts a new post and returns the populated Post record.
	CreatePost(ctx context.Context, communityID, authorID, title string, body, url *string, postType string) (*Post, error)

	// GetPost retrieves a post by its UUID. Returns ErrPostNotFound if not found.
	GetPost(ctx context.Context, postID string) (*Post, error)

	// UpdatePost updates the title and body of a post, setting edited_at.
	// Returns ErrPostNotFound if the post is deleted or not found.
	UpdatePost(ctx context.Context, postID, title string, body *string) (*Post, error)

	// DeletePost soft-deletes a post by setting is_deleted=true.
	DeletePost(ctx context.Context, postID string) error

	// GetPostCreatedAt returns the created_at timestamp for a post.
	// Used by the vote service to compute hot_score.
	GetPostCreatedAt(ctx context.Context, postID string) (time.Time, error)
}

// postgresPostRepository is the PostgreSQL implementation of PostRepository.
type postgresPostRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresPostRepository creates a new PostgreSQL-backed PostRepository.
func NewPostgresPostRepository(pool *pgxpool.Pool) PostRepository {
	return &postgresPostRepository{pool: pool}
}

// scanPost scans a row into a Post struct — used by CreatePost, GetPost, UpdatePost.
func scanPost(row pgx.Row) (*Post, error) {
	p := &Post{}
	err := row.Scan(
		&p.ID,
		&p.CommunityID,
		&p.AuthorID,
		&p.Title,
		&p.Body,
		&p.URL,
		&p.PostType,
		&p.Upvotes,
		&p.Downvotes,
		&p.Score,
		&p.HotScore,
		&p.IsDeleted,
		&p.EditedAt,
		&p.CreatedAt,
		&p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return p, nil
}

const postColumns = `id, community_id, author_id, title, body, url, post_type,
	upvotes, downvotes, score, hot_score, is_deleted, edited_at, created_at, updated_at`

// CreatePost inserts a new post row and returns all columns via RETURNING.
// Parameterized query prevents SQL injection (T-03 threat model).
func (r *postgresPostRepository) CreatePost(ctx context.Context, communityID, authorID, title string, body, url *string, postType string) (*Post, error) {
	const query = `
		INSERT INTO posts (community_id, author_id, title, body, url, post_type)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING ` + postColumns

	p, err := scanPost(r.pool.QueryRow(ctx, query, communityID, authorID, title, body, url, postType))
	if err != nil {
		return nil, err
	}
	return p, nil
}

// GetPost retrieves the post with the given UUID primary key.
// Returns ErrPostNotFound if no matching post exists.
// Parameterized query prevents SQL injection.
func (r *postgresPostRepository) GetPost(ctx context.Context, postID string) (*Post, error) {
	const query = `
		SELECT ` + postColumns + `
		FROM posts
		WHERE id = $1`

	p, err := scanPost(r.pool.QueryRow(ctx, query, postID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPostNotFound
		}
		return nil, err
	}
	return p, nil
}

// UpdatePost updates title and body for a non-deleted post and sets edited_at=now().
// Returns ErrPostNotFound if the post is deleted or does not exist.
// T-03-04: authorization (author check) happens in service layer before calling this.
func (r *postgresPostRepository) UpdatePost(ctx context.Context, postID, title string, body *string) (*Post, error) {
	const query = `
		UPDATE posts
		SET title = $2, body = $3, edited_at = now(), updated_at = now()
		WHERE id = $1 AND NOT is_deleted
		RETURNING ` + postColumns

	p, err := scanPost(r.pool.QueryRow(ctx, query, postID, title, body))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPostNotFound
		}
		return nil, err
	}
	return p, nil
}

// DeletePost soft-deletes a post by setting is_deleted=true.
// Does not return an error if the post is already deleted.
// T-03-04: authorization (author check) happens in service layer before calling this.
func (r *postgresPostRepository) DeletePost(ctx context.Context, postID string) error {
	const query = `UPDATE posts SET is_deleted = true, updated_at = now() WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, postID)
	return err
}

// GetPostCreatedAt returns the created_at timestamp for a post.
// Used by the vote service to compute Hacker News-style hot_score.
func (r *postgresPostRepository) GetPostCreatedAt(ctx context.Context, postID string) (time.Time, error) {
	const query = `SELECT created_at FROM posts WHERE id = $1`
	var createdAt time.Time
	err := r.pool.QueryRow(ctx, query, postID).Scan(&createdAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return time.Time{}, ErrPostNotFound
		}
		return time.Time{}, err
	}
	return createdAt, nil
}
