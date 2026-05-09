package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrCommentVoteNotFound is returned when no comment vote matches the query.
var ErrCommentVoteNotFound = errors.New("comment vote not found")

// CommentVote represents a row in the comment_votes table.
type CommentVote struct {
	UserID    string
	CommentID string
	Direction string // "up" or "down"
}

// CommentVoteRepository defines the persistence operations for comment votes.
type CommentVoteRepository interface {
	// CastVote upserts a vote for (userID, commentID) and atomically recounts
	// upvotes/downvotes/score and updates best_score and controversial_score.
	CastVote(ctx context.Context, userID, commentID, direction string, bestScore, controversialScore float64) error

	// GetVote retrieves the current vote direction for a user+comment pair.
	// Returns ErrCommentVoteNotFound if no vote exists.
	GetVote(ctx context.Context, userID, commentID string) (*CommentVote, error)

	// RemoveVote deletes a vote for (userID, commentID) and atomically recounts.
	RemoveVote(ctx context.Context, userID, commentID string, bestScore, controversialScore float64) error
}

// postgresCommentVoteRepository is the PostgreSQL implementation of CommentVoteRepository.
type postgresCommentVoteRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresCommentVoteRepository creates a new PostgreSQL-backed CommentVoteRepository.
func NewPostgresCommentVoteRepository(pool *pgxpool.Pool) CommentVoteRepository {
	return &postgresCommentVoteRepository{pool: pool}
}

// commentRecountQuery updates upvotes, downvotes, score, best_score, and controversial_score
// for a comment by counting from the comment_votes table in the same transaction.
// $1 = comment_id (UUID), $2 = best_score (float64), $3 = controversial_score (float64)
// T-04-05: recount from the votes table is the source of truth — prevents vote inflation.
const commentRecountQuery = `
	UPDATE comments SET
		upvotes   = (SELECT COUNT(*) FROM comment_votes WHERE comment_id = $1 AND direction = 'up'),
		downvotes = (SELECT COUNT(*) FROM comment_votes WHERE comment_id = $1 AND direction = 'down'),
		score     = (SELECT COUNT(*) FILTER (WHERE direction = 'up') - COUNT(*) FILTER (WHERE direction = 'down') FROM comment_votes WHERE comment_id = $1),
		best_score          = $2,
		controversial_score = $3,
		updated_at          = now()
	WHERE id = $1`

// CastVote upserts the vote for (userID, commentID) and recounts in a single transaction.
// T-04-05: ON CONFLICT (user_id, comment_id) enforces one vote per user per comment at DB level.
func (r *postgresCommentVoteRepository) CastVote(ctx context.Context, userID, commentID, direction string, bestScore, controversialScore float64) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	const upsertQuery = `
		INSERT INTO comment_votes (user_id, comment_id, direction, updated_at)
		VALUES ($1, $2, $3, now())
		ON CONFLICT (user_id, comment_id)
		DO UPDATE SET direction = EXCLUDED.direction, updated_at = now()`

	if _, err := tx.Exec(ctx, upsertQuery, userID, commentID, direction); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, commentRecountQuery, commentID, bestScore, controversialScore); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// GetVote retrieves the current vote for a user+comment pair.
// Returns ErrCommentVoteNotFound if the user has not voted on this comment.
func (r *postgresCommentVoteRepository) GetVote(ctx context.Context, userID, commentID string) (*CommentVote, error) {
	const query = `SELECT user_id, comment_id, direction FROM comment_votes WHERE user_id = $1 AND comment_id = $2`

	v := &CommentVote{}
	err := r.pool.QueryRow(ctx, query, userID, commentID).Scan(&v.UserID, &v.CommentID, &v.Direction)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCommentVoteNotFound
		}
		return nil, err
	}
	return v, nil
}

// RemoveVote deletes the vote for (userID, commentID) and recounts in a single transaction.
func (r *postgresCommentVoteRepository) RemoveVote(ctx context.Context, userID, commentID string, bestScore, controversialScore float64) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	const deleteQuery = `DELETE FROM comment_votes WHERE user_id = $1 AND comment_id = $2`
	if _, err := tx.Exec(ctx, deleteQuery, userID, commentID); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, commentRecountQuery, commentID, bestScore, controversialScore); err != nil {
		return err
	}

	return tx.Commit(ctx)
}
