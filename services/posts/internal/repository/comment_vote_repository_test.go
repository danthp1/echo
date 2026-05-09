//go:build integration

package repository_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/dthoesen/reddit-clone/services/posts/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newCommentVoteTestComment creates a post and a single comment for vote tests.
// Depends on newCommentTestPost defined in comment_repository_test.go.
func newCommentVoteTestComment(t *testing.T, prefix string) *repository.Comment {
	t.Helper()
	ctx := context.Background()
	_, post := newCommentTestPost(t, fmt.Sprintf("cvote_%s_%d", prefix, time.Now().UnixNano()))
	commentRepo := repository.NewPostgresCommentRepository(testPool)
	comment, err := commentRepo.CreateComment(ctx, post.ID, nil, "user-1", prefix+" comment body", 0)
	require.NoError(t, err)
	return comment
}

// TestCommentVoteCastUp verifies that casting an upvote is recorded with direction="up".
func TestCommentVoteCastUp(t *testing.T) {
	ctx := context.Background()
	comment := newCommentVoteTestComment(t, "castup")
	voteRepo := repository.NewPostgresCommentVoteRepository(testPool)

	const userID = "11111111-1111-1111-aaaa-111111111111"

	err := voteRepo.CastVote(ctx, userID, comment.ID, "up", 1.0, 0.0)
	require.NoError(t, err)

	vote, err := voteRepo.GetVote(ctx, userID, comment.ID)
	require.NoError(t, err)
	require.NotNil(t, vote)
	assert.Equal(t, "up", vote.Direction)
	assert.Equal(t, userID, vote.UserID)
	assert.Equal(t, comment.ID, vote.CommentID)
}

// TestCommentVoteCastIdempotent verifies THREAT T-04-05: casting the same direction twice
// does NOT inflate the score — ON CONFLICT DO UPDATE enforces idempotency at DB level.
func TestCommentVoteCastIdempotent(t *testing.T) {
	ctx := context.Background()
	comment := newCommentVoteTestComment(t, "idempotent")
	voteRepo := repository.NewPostgresCommentVoteRepository(testPool)
	commentRepo := repository.NewPostgresCommentRepository(testPool)

	const userID = "22222222-2222-2222-aaaa-222222222222"

	// Cast upvote once
	err := voteRepo.CastVote(ctx, userID, comment.ID, "up", 1.0, 0.0)
	require.NoError(t, err)

	// Cast upvote again (same direction = idempotent)
	err = voteRepo.CastVote(ctx, userID, comment.ID, "up", 1.0, 0.0)
	require.NoError(t, err)

	// Score should be 1 (not 2) — DB-level PK constraint prevents double counting
	updated, err := commentRepo.GetComment(ctx, comment.ID)
	require.NoError(t, err)
	assert.Equal(t, 1, updated.Upvotes, "upvotes should be 1, not 2 (idempotent upsert)")
	assert.Equal(t, 0, updated.Downvotes)
	assert.Equal(t, 1, updated.Score)
}

// TestCommentVoteCastDirectionChange verifies that changing vote direction updates counts correctly.
// After switching from "up" to "down": upvotes=0, downvotes=1, score=-1.
func TestCommentVoteCastDirectionChange(t *testing.T) {
	ctx := context.Background()
	comment := newCommentVoteTestComment(t, "dirchange")
	voteRepo := repository.NewPostgresCommentVoteRepository(testPool)
	commentRepo := repository.NewPostgresCommentRepository(testPool)

	const userID = "33333333-3333-3333-aaaa-333333333333"

	// Cast UP
	err := voteRepo.CastVote(ctx, userID, comment.ID, "up", 1.0, 0.0)
	require.NoError(t, err)

	// Change to DOWN
	err = voteRepo.CastVote(ctx, userID, comment.ID, "down", -1.0, 0.5)
	require.NoError(t, err)

	updated, err := commentRepo.GetComment(ctx, comment.ID)
	require.NoError(t, err)
	assert.Equal(t, 0, updated.Upvotes, "upvotes should be 0 after switching to down")
	assert.Equal(t, 1, updated.Downvotes)
	assert.Equal(t, -1, updated.Score)

	// Vote direction should reflect new direction
	vote, err := voteRepo.GetVote(ctx, userID, comment.ID)
	require.NoError(t, err)
	assert.Equal(t, "down", vote.Direction)
}

// TestCommentVoteScoreRecount verifies THREAT T-04-06: best_score and controversial_score
// are set atomically via the recount query in the same transaction.
func TestCommentVoteScoreRecount(t *testing.T) {
	ctx := context.Background()
	comment := newCommentVoteTestComment(t, "scorerecount")
	voteRepo := repository.NewPostgresCommentVoteRepository(testPool)
	commentRepo := repository.NewPostgresCommentRepository(testPool)

	const userID = "44444444-4444-4444-aaaa-444444444444"
	const bestScore = 0.5
	const controversialScore = 0.3

	err := voteRepo.CastVote(ctx, userID, comment.ID, "up", bestScore, controversialScore)
	require.NoError(t, err)

	// Re-fetch comment to verify score columns were updated atomically in the same TX
	updated, err := commentRepo.GetComment(ctx, comment.ID)
	require.NoError(t, err)
	assert.InDelta(t, bestScore, updated.BestScore, 0.001, "best_score should be set by recount query")
	assert.InDelta(t, controversialScore, updated.ControversialScore, 0.001, "controversial_score should be set by recount query")
}

// TestCommentVoteRemove verifies that RemoveVote deletes the vote and resets scores to 0.
func TestCommentVoteRemove(t *testing.T) {
	ctx := context.Background()
	comment := newCommentVoteTestComment(t, "remove")
	voteRepo := repository.NewPostgresCommentVoteRepository(testPool)
	commentRepo := repository.NewPostgresCommentRepository(testPool)

	const userID = "55555555-5555-5555-aaaa-555555555555"

	// Cast vote
	err := voteRepo.CastVote(ctx, userID, comment.ID, "up", 1.0, 0.0)
	require.NoError(t, err)

	// Remove vote
	err = voteRepo.RemoveVote(ctx, userID, comment.ID, 0.0, 0.0)
	require.NoError(t, err)

	// GetVote should return ErrCommentVoteNotFound
	_, err = voteRepo.GetVote(ctx, userID, comment.ID)
	require.Error(t, err)
	assert.ErrorIs(t, err, repository.ErrCommentVoteNotFound)

	// Score should be 0 after removal
	updated, err := commentRepo.GetComment(ctx, comment.ID)
	require.NoError(t, err)
	assert.Equal(t, 0, updated.Upvotes)
	assert.Equal(t, 0, updated.Downvotes)
	assert.Equal(t, 0, updated.Score)
}

// TestCommentVoteRemoveIdempotent verifies that removing a non-existent vote returns no error.
// DELETE WHERE ... affecting 0 rows is a valid no-op.
func TestCommentVoteRemoveIdempotent(t *testing.T) {
	ctx := context.Background()
	comment := newCommentVoteTestComment(t, "removeidem")
	voteRepo := repository.NewPostgresCommentVoteRepository(testPool)

	const userID = "66666666-6666-6666-aaaa-666666666666"

	// Remove when no vote exists — should not error
	err := voteRepo.RemoveVote(ctx, userID, comment.ID, 0.0, 0.0)
	require.NoError(t, err, "removing a non-existent vote should not error")
}
