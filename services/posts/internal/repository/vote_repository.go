package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrVoteNotFound is returned when no vote matches the user+post query.
var ErrVoteNotFound = errors.New("vote not found")

// Vote represents a row in the votes table.
type Vote struct {
	UserID    string
	PostID    string
	Direction string // "up" or "down"
}

// VoteRepository defines the persistence operations for post votes.
type VoteRepository interface {
	// CastVote upserts a vote and atomically recounts upvotes/downvotes/score + updates hot_score.
	CastVote(ctx context.Context, userID, postID, direction string, hotScore float64) error

	// GetVote retrieves the current vote direction for a user+post pair.
	// Returns ErrVoteNotFound if no vote exists.
	GetVote(ctx context.Context, userID, postID string) (*Vote, error)

	// RemoveVote deletes a vote and atomically recounts upvotes/downvotes/score + updates hot_score.
	RemoveVote(ctx context.Context, userID, postID string, hotScore float64) error
}

// postgresVoteRepository is the PostgreSQL implementation of VoteRepository.
type postgresVoteRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresVoteRepository creates a new PostgreSQL-backed VoteRepository.
func NewPostgresVoteRepository(pool *pgxpool.Pool) VoteRepository {
	return &postgresVoteRepository{pool: pool}
}

// recountQuery updates upvotes, downvotes, score, and hot_score for a post
// by counting from the votes table in the same transaction.
// $1 = post_id (UUID), $2 = hot_score (float64)
const recountQuery = `
	UPDATE posts SET
		upvotes   = (SELECT COUNT(*) FROM votes WHERE post_id = $1 AND direction = 'up'),
		downvotes = (SELECT COUNT(*) FROM votes WHERE post_id = $1 AND direction = 'down'),
		score     = (SELECT COUNT(*) FILTER (WHERE direction = 'up') -
		                     COUNT(*) FILTER (WHERE direction = 'down')
		             FROM votes WHERE post_id = $1),
		hot_score  = $2,
		updated_at = now()
	WHERE id = $1`

// CastVote upserts the vote for (userID, postID) and recounts in a single transaction.
// The hot_score is pre-computed in Go (T-03-07 mitigation: recount is source of truth).
// T-03-03: ON CONFLICT (user_id, post_id) enforces one vote per user per post at DB level.
func (r *postgresVoteRepository) CastVote(ctx context.Context, userID, postID, direction string, hotScore float64) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	// Upsert the vote — direction change silently replaces the old row
	const upsertQuery = `
		INSERT INTO votes (user_id, post_id, direction, updated_at)
		VALUES ($1, $2, $3, now())
		ON CONFLICT (user_id, post_id)
		DO UPDATE SET direction = EXCLUDED.direction, updated_at = now()`

	if _, err := tx.Exec(ctx, upsertQuery, userID, postID, direction); err != nil {
		return err
	}

	// Recount scores and set pre-computed hot_score
	if _, err := tx.Exec(ctx, recountQuery, postID, hotScore); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// GetVote retrieves the current vote for a user+post pair.
// Returns ErrVoteNotFound if the user has not voted on this post.
func (r *postgresVoteRepository) GetVote(ctx context.Context, userID, postID string) (*Vote, error) {
	const query = `SELECT user_id, post_id, direction FROM votes WHERE user_id = $1 AND post_id = $2`

	v := &Vote{}
	err := r.pool.QueryRow(ctx, query, userID, postID).Scan(&v.UserID, &v.PostID, &v.Direction)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrVoteNotFound
		}
		return nil, err
	}
	return v, nil
}

// RemoveVote deletes the vote for (userID, postID) and recounts in a single transaction.
// hot_score is pre-computed in Go before calling this method.
func (r *postgresVoteRepository) RemoveVote(ctx context.Context, userID, postID string, hotScore float64) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	const deleteQuery = `DELETE FROM votes WHERE user_id = $1 AND post_id = $2`
	if _, err := tx.Exec(ctx, deleteQuery, userID, postID); err != nil {
		return err
	}

	// Recount scores and set pre-computed hot_score
	if _, err := tx.Exec(ctx, recountQuery, postID, hotScore); err != nil {
		return err
	}

	return tx.Commit(ctx)
}
