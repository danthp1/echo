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

// newCommentTestPost creates a community + post for comment tests.
// prefix must be unique per test to avoid constraint conflicts.
func newCommentTestPost(t *testing.T, prefix string) (*repository.Community, *repository.Post) {
	t.Helper()
	ctx := context.Background()
	communityRepo := repository.NewPostgresCommunityRepository(testPool)
	postRepo := repository.NewPostgresPostRepository(testPool)

	slug := fmt.Sprintf("comm_%s_%d", prefix, time.Now().UnixNano())
	comm, err := communityRepo.CreateCommunity(ctx, slug, slug, "test community", "user-1")
	require.NoError(t, err)

	body := "test body"
	post, err := postRepo.CreatePost(ctx, comm.ID, "user-1", prefix+" title", &body, nil, "text")
	require.NoError(t, err)

	return comm, post
}

// TestCreateCommentTopLevel verifies that a top-level comment has depth=0, correct body, and post_id.
func TestCreateCommentTopLevel(t *testing.T) {
	ctx := context.Background()
	_, post := newCommentTestPost(t, "toplevel")
	commentRepo := repository.NewPostgresCommentRepository(testPool)

	comment, err := commentRepo.CreateComment(ctx, post.ID, nil, "user-1", "top level body", 0)
	require.NoError(t, err)
	require.NotNil(t, comment)

	assert.NotEmpty(t, comment.ID)
	assert.Equal(t, post.ID, comment.PostID)
	assert.Nil(t, comment.ParentCommentID)
	assert.Equal(t, "user-1", comment.AuthorID)
	assert.Equal(t, "top level body", comment.Body)
	assert.Equal(t, 0, comment.Depth)
	assert.False(t, comment.IsDeleted)
}

// TestCreateCommentReply verifies that a reply has depth=1 and its parent_comment_id matches the parent.
func TestCreateCommentReply(t *testing.T) {
	ctx := context.Background()
	_, post := newCommentTestPost(t, "reply")
	commentRepo := repository.NewPostgresCommentRepository(testPool)

	parent, err := commentRepo.CreateComment(ctx, post.ID, nil, "user-1", "parent body", 0)
	require.NoError(t, err)

	reply, err := commentRepo.CreateComment(ctx, post.ID, &parent.ID, "user-2", "reply body", 1)
	require.NoError(t, err)
	require.NotNil(t, reply)

	assert.Equal(t, 1, reply.Depth)
	require.NotNil(t, reply.ParentCommentID)
	assert.Equal(t, parent.ID, *reply.ParentCommentID)
	assert.Equal(t, post.ID, reply.PostID)
}

// TestGetCommentTreeFlat verifies the recursive CTE returns all comments at the correct depths.
// Creates: 2 top-level comments, 2 replies to first comment (depth 1), 1 reply to a reply (depth 2).
func TestGetCommentTreeFlat(t *testing.T) {
	ctx := context.Background()
	_, post := newCommentTestPost(t, "treeflat")
	commentRepo := repository.NewPostgresCommentRepository(testPool)

	// Create 2 top-level comments
	topA, err := commentRepo.CreateComment(ctx, post.ID, nil, "user-1", "top A", 0)
	require.NoError(t, err)
	_, err = commentRepo.CreateComment(ctx, post.ID, nil, "user-2", "top B", 0)
	require.NoError(t, err)

	// Create 2 replies to topA (depth 1)
	replyA1, err := commentRepo.CreateComment(ctx, post.ID, &topA.ID, "user-3", "reply A1", 1)
	require.NoError(t, err)
	_, err = commentRepo.CreateComment(ctx, post.ID, &topA.ID, "user-4", "reply A2", 1)
	require.NoError(t, err)

	// Create 1 reply to replyA1 (depth 2)
	_, err = commentRepo.CreateComment(ctx, post.ID, &replyA1.ID, "user-5", "reply A1-1", 2)
	require.NoError(t, err)

	tree, err := commentRepo.GetCommentTree(ctx, post.ID)
	require.NoError(t, err)
	assert.Len(t, tree, 5)

	// Collect depth values
	depths := make(map[int]int)
	for _, c := range tree {
		depths[c.Depth]++
		assert.Equal(t, post.ID, c.PostID)
	}
	assert.Equal(t, 2, depths[0], "should have 2 top-level comments (depth 0)")
	assert.Equal(t, 2, depths[1], "should have 2 depth-1 replies")
	assert.Equal(t, 1, depths[2], "should have 1 depth-2 reply")
}

// TestGetCommentTreeDeletedPreserved verifies that deleted parents remain in the tree
// with is_deleted=true, and children are not pruned.
func TestGetCommentTreeDeletedPreserved(t *testing.T) {
	ctx := context.Background()
	_, post := newCommentTestPost(t, "deletedpreserved")
	commentRepo := repository.NewPostgresCommentRepository(testPool)

	parent, err := commentRepo.CreateComment(ctx, post.ID, nil, "user-1", "parent to delete", 0)
	require.NoError(t, err)

	child, err := commentRepo.CreateComment(ctx, post.ID, &parent.ID, "user-2", "child body", 1)
	require.NoError(t, err)

	// Delete parent
	err = commentRepo.DeleteComment(ctx, parent.ID)
	require.NoError(t, err)

	tree, err := commentRepo.GetCommentTree(ctx, post.ID)
	require.NoError(t, err)
	assert.Len(t, tree, 2, "both parent and child should be in the tree")

	// Check that parent has is_deleted=true
	treeByID := make(map[string]*repository.Comment)
	for _, c := range tree {
		treeByID[c.ID] = c
	}

	assert.True(t, treeByID[parent.ID].IsDeleted, "parent should have is_deleted=true")
	assert.False(t, treeByID[child.ID].IsDeleted, "child should not be deleted")
	assert.Equal(t, 1, treeByID[child.ID].Depth, "child should have correct depth")
}

// TestGetCommentTreeDepthLimit verifies that a chain of 9 comments (depth 0–8) is fully returned.
// The service layer rejects depth >= 9 at insert time; the CTE covers depth <= 8.
func TestGetCommentTreeDepthLimit(t *testing.T) {
	ctx := context.Background()
	_, post := newCommentTestPost(t, "depthlimit")
	commentRepo := repository.NewPostgresCommentRepository(testPool)

	// Create a chain: 9 comments, depth 0 through 8
	var parentID *string
	for depth := 0; depth <= 8; depth++ {
		body := fmt.Sprintf("depth %d comment", depth)
		comment, err := commentRepo.CreateComment(ctx, post.ID, parentID, "user-1", body, depth)
		require.NoError(t, err)
		parentID = &comment.ID
	}

	tree, err := commentRepo.GetCommentTree(ctx, post.ID)
	require.NoError(t, err)
	assert.Len(t, tree, 9, "all 9 comments (depth 0–8) should be returned")

	// Verify depth values 0–8 are all present
	depthSet := make(map[int]bool)
	for _, c := range tree {
		depthSet[c.Depth] = true
	}
	for d := 0; d <= 8; d++ {
		assert.True(t, depthSet[d], "depth %d should be present", d)
	}
}

// TestUpdateComment verifies that UpdateComment changes the body and sets edited_at.
func TestUpdateComment(t *testing.T) {
	ctx := context.Background()
	_, post := newCommentTestPost(t, "update")
	commentRepo := repository.NewPostgresCommentRepository(testPool)

	comment, err := commentRepo.CreateComment(ctx, post.ID, nil, "user-1", "original body", 0)
	require.NoError(t, err)
	assert.Nil(t, comment.EditedAt, "edited_at should be nil on fresh comment")

	updated, err := commentRepo.UpdateComment(ctx, comment.ID, "updated body")
	require.NoError(t, err)
	require.NotNil(t, updated)

	assert.Equal(t, "updated body", updated.Body)
	assert.NotNil(t, updated.EditedAt, "edited_at should be set after update")
}

// TestDeleteComment verifies that DeleteComment sets is_deleted=true while body remains in DB.
func TestDeleteComment(t *testing.T) {
	ctx := context.Background()
	_, post := newCommentTestPost(t, "delete")
	commentRepo := repository.NewPostgresCommentRepository(testPool)

	comment, err := commentRepo.CreateComment(ctx, post.ID, nil, "user-1", "will be deleted", 0)
	require.NoError(t, err)

	err = commentRepo.DeleteComment(ctx, comment.ID)
	require.NoError(t, err)

	// Re-fetch to verify is_deleted=true and body is preserved
	fetched, err := commentRepo.GetComment(ctx, comment.ID)
	require.NoError(t, err)
	assert.True(t, fetched.IsDeleted, "is_deleted should be true after delete")
	assert.Equal(t, "will be deleted", fetched.Body, "body should remain in DB (masking is service layer responsibility)")
}

// TestListUserComments verifies that ListUserComments returns comments by a user ordered by created_at DESC.
func TestListUserComments(t *testing.T) {
	ctx := context.Background()
	_, post := newCommentTestPost(t, "listusercomments")
	commentRepo := repository.NewPostgresCommentRepository(testPool)

	const authorID = "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"

	// Create 3 comments by the same author
	_, err := commentRepo.CreateComment(ctx, post.ID, nil, authorID, "first comment", 0)
	require.NoError(t, err)
	_, err = commentRepo.CreateComment(ctx, post.ID, nil, authorID, "second comment", 0)
	require.NoError(t, err)
	_, err = commentRepo.CreateComment(ctx, post.ID, nil, authorID, "third comment", 0)
	require.NoError(t, err)

	comments, err := commentRepo.ListUserComments(ctx, authorID, "", "", 10)
	require.NoError(t, err)
	assert.Len(t, comments, 3)

	// Verify they are ordered by created_at DESC
	for i := 1; i < len(comments); i++ {
		assert.True(t,
			!comments[i].CreatedAt.After(comments[i-1].CreatedAt),
			"comments should be ordered by created_at DESC",
		)
	}
}

// TestGetCommentKarma verifies that GetCommentKarma returns the correct sum of scores.
// Casts votes via CommentVoteRepository to atomically update comment scores,
// then asserts that GetCommentKarma aggregates correctly.
func TestGetCommentKarma(t *testing.T) {
	ctx := context.Background()
	_, post := newCommentTestPost(t, "commentkarma")
	commentRepo := repository.NewPostgresCommentRepository(testPool)
	voteRepo := repository.NewPostgresCommentVoteRepository(testPool)

	const authorID = "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"

	// Create 3 comments by the author (score starts at 0)
	c1, err := commentRepo.CreateComment(ctx, post.ID, nil, authorID, "karma comment 1", 0)
	require.NoError(t, err)
	c2, err := commentRepo.CreateComment(ctx, post.ID, nil, authorID, "karma comment 2", 0)
	require.NoError(t, err)
	c3, err := commentRepo.CreateComment(ctx, post.ID, nil, authorID, "karma comment 3", 0)
	require.NoError(t, err)

	// Cast upvotes: c1 gets 2 upvotes (score=2), c2 gets 1 upvote (score=1), c3 gets none (score=0)
	require.NoError(t, voteRepo.CastVote(ctx, "voter-1111-1111-1111-111111111111", c1.ID, "up", 1.0, 0.0))
	require.NoError(t, voteRepo.CastVote(ctx, "voter-2222-2222-2222-222222222222", c1.ID, "up", 1.0, 0.0))
	require.NoError(t, voteRepo.CastVote(ctx, "voter-3333-3333-3333-333333333333", c2.ID, "up", 1.0, 0.0))

	// Verify c3 is not involved
	_ = c3

	karma, err := commentRepo.GetCommentKarma(ctx, authorID)
	require.NoError(t, err)
	assert.Equal(t, 3, karma, "karma should be sum of all non-deleted comment scores: 2+1+0=3")
}
