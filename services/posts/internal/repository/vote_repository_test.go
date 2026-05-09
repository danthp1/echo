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

// newVoteTestPost creates a community + post for vote tests.
// prefix must be unique per test to avoid constraint conflicts.
func newVoteTestPost(t *testing.T, prefix string) (*repository.Community, *repository.Post) {
	t.Helper()
	ctx := context.Background()
	commRepo := repository.NewPostgresCommunityRepository(testPool)
	postRepo := repository.NewPostgresPostRepository(testPool)

	slug := fmt.Sprintf("vote_%s", prefix)
	const creatorID = "cccccccc-cccc-cccc-cccc-cccccccccccc"
	community, err := commRepo.CreateCommunity(ctx, slug, slug, "vote test", creatorID)
	require.NoError(t, err)

	post, err := postRepo.CreatePost(ctx, community.ID, creatorID, "Vote Test Post "+prefix, nil, nil, "text")
	require.NoError(t, err)

	return community, post
}

// TestCastVoteIdempotent verifies VOTE-01: casting the same direction twice does NOT
// inflate the score — ON CONFLICT DO UPDATE ensures idempotency.
func TestCastVoteIdempotent(t *testing.T) {
	ctx := context.Background()
	voteRepo := repository.NewPostgresVoteRepository(testPool)
	postRepo := repository.NewPostgresPostRepository(testPool)

	_, post := newVoteTestPost(t, "idem")
	const userID = "dddddddd-dddd-dddd-dddd-dddddddddddd"

	// Cast UP vote once
	err := voteRepo.CastVote(ctx, userID, post.ID, "up", 1.0)
	require.NoError(t, err)

	// Cast UP vote again (same direction = idempotent)
	err = voteRepo.CastVote(ctx, userID, post.ID, "up", 1.0)
	require.NoError(t, err)

	// Score should be 1 (not 2)
	updated, err := postRepo.GetPost(ctx, post.ID)
	require.NoError(t, err)
	assert.Equal(t, 1, updated.Upvotes, "upvotes should be 1, not 2 (idempotent upsert)")
	assert.Equal(t, 0, updated.Downvotes)
	assert.Equal(t, 1, updated.Score)
}

// TestCastVoteDirectionChange verifies that changing vote direction updates counts correctly.
func TestCastVoteDirectionChange(t *testing.T) {
	ctx := context.Background()
	voteRepo := repository.NewPostgresVoteRepository(testPool)
	postRepo := repository.NewPostgresPostRepository(testPool)

	_, post := newVoteTestPost(t, "dirchange")
	const userID = "eeeeeeee-eeee-eeee-eeee-eeeeeeeeeeee"

	// Cast UP
	err := voteRepo.CastVote(ctx, userID, post.ID, "up", 1.0)
	require.NoError(t, err)

	// Change to DOWN
	err = voteRepo.CastVote(ctx, userID, post.ID, "down", -1.0)
	require.NoError(t, err)

	updated, err := postRepo.GetPost(ctx, post.ID)
	require.NoError(t, err)
	assert.Equal(t, 0, updated.Upvotes)
	assert.Equal(t, 1, updated.Downvotes)
	assert.Equal(t, -1, updated.Score)
}

// TestHotScoreUpdated verifies VOTE-03: hot_score is updated in the same TX as the vote.
func TestHotScoreUpdated(t *testing.T) {
	ctx := context.Background()
	voteRepo := repository.NewPostgresVoteRepository(testPool)
	postRepo := repository.NewPostgresPostRepository(testPool)

	_, post := newVoteTestPost(t, "hotscore")
	const userID = "ffffffff-ffff-ffff-ffff-ffffffffffff"
	const hotScore = 42.5

	err := voteRepo.CastVote(ctx, userID, post.ID, "up", hotScore)
	require.NoError(t, err)

	updated, err := postRepo.GetPost(ctx, post.ID)
	require.NoError(t, err)
	assert.InDelta(t, hotScore, updated.HotScore, 0.001, "hot_score should match the value passed to CastVote")
}

// TestGetVote verifies that GetVote returns the correct direction after casting,
// and ErrVoteNotFound for a user who has not voted.
func TestGetVote(t *testing.T) {
	ctx := context.Background()
	voteRepo := repository.NewPostgresVoteRepository(testPool)

	_, post := newVoteTestPost(t, "getvote")
	const voterID = "11111111-aaaa-aaaa-aaaa-111111111111"
	const nonVoterID = "22222222-bbbb-bbbb-bbbb-222222222222"

	// Cast vote
	err := voteRepo.CastVote(ctx, voterID, post.ID, "up", 1.0)
	require.NoError(t, err)

	// GetVote for voter should return direction="up"
	vote, err := voteRepo.GetVote(ctx, voterID, post.ID)
	require.NoError(t, err)
	require.NotNil(t, vote)
	assert.Equal(t, "up", vote.Direction)
	assert.Equal(t, voterID, vote.UserID)
	assert.Equal(t, post.ID, vote.PostID)

	// GetVote for non-voter should return ErrVoteNotFound
	_, err = voteRepo.GetVote(ctx, nonVoterID, post.ID)
	require.Error(t, err)
	assert.ErrorIs(t, err, repository.ErrVoteNotFound)
}

// TestRemoveVote verifies that RemoveVote deletes the vote and resets the score to 0.
func TestRemoveVote(t *testing.T) {
	ctx := context.Background()
	voteRepo := repository.NewPostgresVoteRepository(testPool)
	postRepo := repository.NewPostgresPostRepository(testPool)

	_, post := newVoteTestPost(t, "removevote")
	const userID = "33333333-cccc-cccc-cccc-333333333333"

	// Cast vote
	err := voteRepo.CastVote(ctx, userID, post.ID, "up", 1.0)
	require.NoError(t, err)

	// Remove vote
	err = voteRepo.RemoveVote(ctx, userID, post.ID, 0.0)
	require.NoError(t, err)

	// GetVote should now return ErrVoteNotFound
	_, err = voteRepo.GetVote(ctx, userID, post.ID)
	require.Error(t, err)
	assert.ErrorIs(t, err, repository.ErrVoteNotFound)

	// Score should be 0
	updated, err := postRepo.GetPost(ctx, post.ID)
	require.NoError(t, err)
	assert.Equal(t, 0, updated.Score)
	assert.Equal(t, 0, updated.Upvotes)
}

// TestListPostsTopSort verifies VOTE-04: ListPosts with sort="top" returns posts in
// descending score order.
func TestListPostsTopSort(t *testing.T) {
	ctx := context.Background()
	voteRepo := repository.NewPostgresVoteRepository(testPool)
	postRepo := repository.NewPostgresPostRepository(testPool)

	// Create community + 3 posts
	commRepo := repository.NewPostgresCommunityRepository(testPool)
	slug := fmt.Sprintf("top_sort_%d", time.Now().UnixNano())
	const creatorID = "44444444-cccc-cccc-cccc-444444444444"
	community, err := commRepo.CreateCommunity(ctx, slug, slug, "top sort test", creatorID)
	require.NoError(t, err)

	post1, err := postRepo.CreatePost(ctx, community.ID, creatorID, "Low Score Post", nil, nil, "text")
	require.NoError(t, err)
	post2, err := postRepo.CreatePost(ctx, community.ID, creatorID, "High Score Post", nil, nil, "text")
	require.NoError(t, err)
	post3, err := postRepo.CreatePost(ctx, community.ID, creatorID, "Mid Score Post", nil, nil, "text")
	require.NoError(t, err)

	// Vote: post2 gets 2 upvotes, post3 gets 1 upvote, post1 gets 0
	user1 := "44444444-1111-1111-1111-444444444444"
	user2 := "44444444-2222-2222-2222-444444444444"

	require.NoError(t, voteRepo.CastVote(ctx, user1, post2.ID, "up", 10.0))
	require.NoError(t, voteRepo.CastVote(ctx, user2, post2.ID, "up", 10.0))
	require.NoError(t, voteRepo.CastVote(ctx, user1, post3.ID, "up", 5.0))

	// List with TOP sort
	posts, err := postRepo.ListPosts(ctx, community.ID, "top", "all", "", "", 10)
	require.NoError(t, err)
	require.Len(t, posts, 3)

	// Highest score first
	assert.Equal(t, post2.ID, posts[0].ID, "post2 (score=2) should be first")
	assert.Equal(t, post3.ID, posts[1].ID, "post3 (score=1) should be second")
	assert.Equal(t, post1.ID, posts[2].ID, "post1 (score=0) should be last")
}

// TestListPostsTopDayFilter verifies VOTE-05: the "day" time filter excludes posts older than 1 day.
func TestListPostsTopDayFilter(t *testing.T) {
	ctx := context.Background()
	postRepo := repository.NewPostgresPostRepository(testPool)

	// Create a dedicated community
	commRepo := repository.NewPostgresCommunityRepository(testPool)
	slug := fmt.Sprintf("dayfilter_%d", time.Now().UnixNano())
	const creatorID = "55555555-cccc-cccc-cccc-555555555555"
	community, err := commRepo.CreateCommunity(ctx, slug, slug, "day filter test", creatorID)
	require.NoError(t, err)

	// Create post "today" — inserts with default now()
	todayPost, err := postRepo.CreatePost(ctx, community.ID, creatorID, "Today Post", nil, nil, "text")
	require.NoError(t, err)

	// Create post "old" — manually set created_at to 3 days ago via direct SQL
	var oldPostID string
	err = testPool.QueryRow(ctx,
		`INSERT INTO posts (community_id, author_id, title, post_type, created_at, updated_at)
		 VALUES ($1, $2, 'Old Post', 'text', now() - INTERVAL '3 days', now() - INTERVAL '3 days')
		 RETURNING id`,
		community.ID, creatorID,
	).Scan(&oldPostID)
	require.NoError(t, err)

	// List with sort=top, time_filter=day — should only return todayPost
	posts, err := postRepo.ListPosts(ctx, community.ID, "top", "day", "", "", 10)
	require.NoError(t, err)

	// Should only contain today's post, not the old one
	foundIDs := make(map[string]bool)
	for _, p := range posts {
		foundIDs[p.ID] = true
	}
	assert.True(t, foundIDs[todayPost.ID], "today's post should be in day-filtered results")
	assert.False(t, foundIDs[oldPostID], "old post (3 days ago) should NOT be in day-filtered results")
}
