package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrCommentNotFound is returned when no comment matches the query.
var ErrCommentNotFound = errors.New("comment not found")

// Comment represents a comment record from the comments table.
type Comment struct {
	ID                 string
	PostID             string
	ParentCommentID    *string
	AuthorID           string
	Body               string
	Upvotes            int
	Downvotes          int
	Score              int
	BestScore          float64
	ControversialScore float64
	Depth              int
	IsDeleted          bool
	IsRemoved          bool
	RemovedBy          *string
	EditedAt           *time.Time
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// CommentsRepository defines the persistence operations for comments.
type CommentsRepository interface {
	// CreateComment inserts a new comment and returns the populated Comment record.
	CreateComment(ctx context.Context, postID string, parentCommentID *string, authorID, body string, depth int) (*Comment, error)

	// GetComment retrieves a comment by its UUID. Returns ErrCommentNotFound if not found.
	GetComment(ctx context.Context, commentID string) (*Comment, error)

	// GetCommentTree returns a flat list of ALL comments for a post (including is_deleted=true)
	// using a recursive CTE, ordered by created_at ASC. The service layer handles sort ordering.
	GetCommentTree(ctx context.Context, postID string) ([]*Comment, error)

	// UpdateComment updates the body of a comment, setting edited_at and updated_at.
	// Returns ErrCommentNotFound if the comment does not exist.
	UpdateComment(ctx context.Context, commentID, body string) (*Comment, error)

	// DeleteComment soft-deletes a comment by setting is_deleted=true.
	// Children are preserved (adjacency list stays intact).
	DeleteComment(ctx context.Context, commentID string) error

	// ListUserComments returns comments by a user using keyset pagination.
	// cursorValue: created_at as RFC3339Nano string (empty = first page)
	// cursorID: UUID tiebreaker from last item (empty = first page)
	// limit: maximum number of comments to return
	ListUserComments(ctx context.Context, userID, cursorValue, cursorID string, limit int) ([]*Comment, error)

	// GetCommentKarma returns the sum of score for all non-deleted comments by a user.
	GetCommentKarma(ctx context.Context, userID string) (int, error)

	// RemoveComment marks a comment as removed by a moderator (is_removed=true, removed_by=moderator UUID).
	// This is distinct from soft-deletion — removed comments are hidden but the tree structure is preserved.
	RemoveComment(ctx context.Context, commentID, removedBy string) error
}

// postgresCommentRepository is the PostgreSQL implementation of CommentsRepository.
type postgresCommentRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresCommentRepository creates a new PostgreSQL-backed CommentsRepository.
func NewPostgresCommentRepository(pool *pgxpool.Pool) CommentsRepository {
	return &postgresCommentRepository{pool: pool}
}

const commentColumns = `id, post_id, parent_comment_id, author_id, body, upvotes, downvotes, score, best_score, controversial_score, depth, is_deleted, is_removed, removed_by, edited_at, created_at, updated_at`

// scanComment scans a row into a Comment struct.
func scanComment(row pgx.Row) (*Comment, error) {
	c := &Comment{}
	err := row.Scan(
		&c.ID,
		&c.PostID,
		&c.ParentCommentID,
		&c.AuthorID,
		&c.Body,
		&c.Upvotes,
		&c.Downvotes,
		&c.Score,
		&c.BestScore,
		&c.ControversialScore,
		&c.Depth,
		&c.IsDeleted,
		&c.IsRemoved,
		&c.RemovedBy,
		&c.EditedAt,
		&c.CreatedAt,
		&c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return c, nil
}

// scanCommentFromRows scans a pgx.Rows result into a Comment struct.
func scanCommentFromRows(rows pgx.Rows) (*Comment, error) {
	c := &Comment{}
	err := rows.Scan(
		&c.ID,
		&c.PostID,
		&c.ParentCommentID,
		&c.AuthorID,
		&c.Body,
		&c.Upvotes,
		&c.Downvotes,
		&c.Score,
		&c.BestScore,
		&c.ControversialScore,
		&c.Depth,
		&c.IsDeleted,
		&c.IsRemoved,
		&c.RemovedBy,
		&c.EditedAt,
		&c.CreatedAt,
		&c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return c, nil
}

// CreateComment inserts a new comment and returns all columns via RETURNING.
// Parameterized query prevents SQL injection (T-04-02 threat model).
func (r *postgresCommentRepository) CreateComment(ctx context.Context, postID string, parentCommentID *string, authorID, body string, depth int) (*Comment, error) {
	const query = `
		INSERT INTO comments (post_id, parent_comment_id, author_id, body, depth)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING ` + commentColumns

	c, err := scanComment(r.pool.QueryRow(ctx, query, postID, parentCommentID, authorID, body, depth))
	if err != nil {
		return nil, err
	}
	return c, nil
}

// GetComment retrieves the comment with the given UUID primary key.
// Returns ErrCommentNotFound if no matching comment exists.
func (r *postgresCommentRepository) GetComment(ctx context.Context, commentID string) (*Comment, error) {
	const query = `
		SELECT ` + commentColumns + `
		FROM comments
		WHERE id = $1`

	c, err := scanComment(r.pool.QueryRow(ctx, query, commentID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCommentNotFound
		}
		return nil, err
	}
	return c, nil
}

// GetCommentTree returns the full flat comment list for a post using a recursive CTE
// that traverses the adjacency list up to depth 8. Returns ALL rows including is_deleted=true
// so the service can apply soft-delete masking while preserving tree structure.
// T-04-04: depth <= 8 filter in the CTE prevents unbounded recursion.
func (r *postgresCommentRepository) GetCommentTree(ctx context.Context, postID string) ([]*Comment, error) {
	// The CTE columns list must match the alias used in the recursive join.
	// We explicitly list columns to avoid ambiguity between the base and recursive parts.
	const query = `
		WITH RECURSIVE comment_tree AS (
			SELECT ` + commentColumns + `
			FROM comments
			WHERE post_id = $1 AND parent_comment_id IS NULL
			UNION ALL
			SELECT c.id, c.post_id, c.parent_comment_id, c.author_id, c.body,
			       c.upvotes, c.downvotes, c.score, c.best_score, c.controversial_score,
			       c.depth, c.is_deleted, c.is_removed, c.removed_by, c.edited_at, c.created_at, c.updated_at
			FROM comments c
			INNER JOIN comment_tree ct ON c.parent_comment_id = ct.id
			WHERE c.depth <= 8
		)
		SELECT * FROM comment_tree ORDER BY created_at ASC, id ASC`

	rows, err := r.pool.Query(ctx, query, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []*Comment
	for rows.Next() {
		c, err := scanCommentFromRows(rows)
		if err != nil {
			return nil, err
		}
		comments = append(comments, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return comments, nil
}

// UpdateComment updates the body of a comment and sets edited_at=now().
// Returns ErrCommentNotFound if the comment does not exist.
// T-04-03: authorization (author check) happens in service layer before calling this.
func (r *postgresCommentRepository) UpdateComment(ctx context.Context, commentID, body string) (*Comment, error) {
	const query = `
		UPDATE comments
		SET body = $2, edited_at = now(), updated_at = now()
		WHERE id = $1
		RETURNING ` + commentColumns

	c, err := scanComment(r.pool.QueryRow(ctx, query, commentID, body))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCommentNotFound
		}
		return nil, err
	}
	return c, nil
}

// DeleteComment soft-deletes a comment by setting is_deleted=true.
// Children are preserved in the tree — the adjacency list is not modified.
// T-04-03: authorization (author check) happens in service layer before calling this.
func (r *postgresCommentRepository) DeleteComment(ctx context.Context, commentID string) error {
	const query = `UPDATE comments SET is_deleted = true, updated_at = now() WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, commentID)
	return err
}

// ListUserComments returns a page of non-deleted comments by a user, ordered by
// created_at DESC, id DESC. Uses keyset pagination for stable paging.
func (r *postgresCommentRepository) ListUserComments(ctx context.Context, userID, cursorValue, cursorID string, limit int) ([]*Comment, error) {
	var (
		query string
		args  []any
	)

	if cursorValue == "" {
		query = `
			SELECT ` + commentColumns + `
			FROM comments
			WHERE author_id = $1 AND NOT is_deleted
			ORDER BY created_at DESC, id DESC
			LIMIT $2`
		args = []any{userID, limit}
	} else {
		query = `
			SELECT ` + commentColumns + `
			FROM comments
			WHERE author_id = $1 AND NOT is_deleted
			  AND (created_at < $2::timestamptz OR (created_at = $2::timestamptz AND id::text < $3))
			ORDER BY created_at DESC, id DESC
			LIMIT $4`
		args = []any{userID, cursorValue, cursorID, limit}
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []*Comment
	for rows.Next() {
		c, err := scanCommentFromRows(rows)
		if err != nil {
			return nil, err
		}
		comments = append(comments, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return comments, nil
}

// GetCommentKarma returns the sum of score for all non-deleted comments by a user.
// Returns 0 if the user has no qualifying comments (COALESCE handles NULL from empty result).
func (r *postgresCommentRepository) GetCommentKarma(ctx context.Context, userID string) (int, error) {
	const query = `SELECT COALESCE(SUM(score), 0) FROM comments WHERE author_id = $1 AND NOT is_deleted`
	var karma int
	err := r.pool.QueryRow(ctx, query, userID).Scan(&karma)
	if err != nil {
		return 0, fmt.Errorf("get comment karma: %w", err)
	}
	return karma, nil
}

// RemoveComment marks a comment as removed by a moderator.
// Sets is_removed=true and removed_by=moderator UUID.
// This is distinct from soft-deletion — the tree adjacency list is preserved
// so child comments remain accessible, but the body is hidden in the service layer.
// Parameterized query prevents SQL injection.
func (r *postgresCommentRepository) RemoveComment(ctx context.Context, commentID, removedBy string) error {
	const query = `
		UPDATE comments
		SET is_removed = true, removed_by = $2::uuid, updated_at = now()
		WHERE id = $1 AND NOT is_deleted`
	_, err := r.pool.Exec(ctx, query, commentID, removedBy)
	return err
}
