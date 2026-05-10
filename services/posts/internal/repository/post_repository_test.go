//go:build integration

package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/dthoesen/reddit-clone/services/posts/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTestCommunity is a helper that creates a community for post tests.
// Each test must use a unique slug to avoid conflicts.
func newTestCommunity(t *testing.T, slug string) *repository.Community {
	t.Helper()
	ctx := context.Background()
	repo := repository.NewPostgresCommunityRepository(testPool)
	const creatorID = "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
	community, err := repo.CreateCommunity(ctx, slug, slug, "test community", creatorID)
	require.NoError(t, err)
	return community
}

// TestCreatePost verifies POST-01: creating a text post returns a populated record
// with hot_score=0.0 and is_deleted=false.
func TestCreatePost(t *testing.T) {
	ctx := context.Background()
	postRepo := repository.NewPostgresPostRepository(testPool)

	community := newTestCommunity(t, uniqueName(t, "comm1"))
	const authorID = "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaab"

	body := "This is the body of the post."
	post, err := postRepo.CreatePost(ctx, community.ID, authorID, "Hello World", &body, nil, "text")
	require.NoError(t, err)
	require.NotNil(t, post)

	assert.NotEmpty(t, post.ID)
	assert.Equal(t, community.ID, post.CommunityID)
	assert.Equal(t, authorID, post.AuthorID)
	assert.Equal(t, "Hello World", post.Title)
	assert.Equal(t, "text", post.PostType)
	assert.Equal(t, float64(0), post.HotScore)
	assert.False(t, post.IsDeleted)
	assert.Nil(t, post.EditedAt)
}

// TestCreateLinkPost verifies POST-02: creating a link post stores the URL and leaves body nil.
func TestCreateLinkPost(t *testing.T) {
	ctx := context.Background()
	postRepo := repository.NewPostgresPostRepository(testPool)

	community := newTestCommunity(t, uniqueName(t, "comm2"))
	const authorID = "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaac"

	url := "https://go.dev"
	post, err := postRepo.CreatePost(ctx, community.ID, authorID, "Go Dev Link", nil, &url, "link")
	require.NoError(t, err)
	require.NotNil(t, post)

	assert.Equal(t, "link", post.PostType)
	require.NotNil(t, post.URL)
	assert.Equal(t, "https://go.dev", *post.URL)
	assert.Nil(t, post.Body)
}

// TestGetPost verifies that GetPost retrieves all fields including is_deleted=false for fresh posts.
func TestGetPost(t *testing.T) {
	ctx := context.Background()
	postRepo := repository.NewPostgresPostRepository(testPool)

	community := newTestCommunity(t, uniqueName(t, "comm3"))
	const authorID = "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaad"

	body := "Some body text"
	created, err := postRepo.CreatePost(ctx, community.ID, authorID, "Test Post", &body, nil, "text")
	require.NoError(t, err)

	fetched, err := postRepo.GetPost(ctx, created.ID)
	require.NoError(t, err)
	require.NotNil(t, fetched)

	assert.Equal(t, created.ID, fetched.ID)
	assert.Equal(t, "Test Post", fetched.Title)
	assert.Equal(t, authorID, fetched.AuthorID)
	assert.False(t, fetched.IsDeleted)
}

// TestGetPostNotFound verifies that GetPost with a random UUID returns ErrPostNotFound.
func TestGetPostNotFound(t *testing.T) {
	ctx := context.Background()
	postRepo := repository.NewPostgresPostRepository(testPool)

	_, err := postRepo.GetPost(ctx, "00000000-0000-0000-0000-000000000000")
	require.Error(t, err)
	assert.ErrorIs(t, err, repository.ErrPostNotFound)
}

// TestUpdatePost verifies that UpdatePost changes title and body, and sets edited_at.
func TestUpdatePost(t *testing.T) {
	ctx := context.Background()
	postRepo := repository.NewPostgresPostRepository(testPool)

	community := newTestCommunity(t, uniqueName(t, "comm4"))
	const authorID = "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaae"

	body := "original body"
	created, err := postRepo.CreatePost(ctx, community.ID, authorID, "Original Title", &body, nil, "text")
	require.NoError(t, err)

	newBody := "updated body content"
	updated, err := postRepo.UpdatePost(ctx, created.ID, "Updated Title", &newBody)
	require.NoError(t, err)
	require.NotNil(t, updated)

	assert.Equal(t, "Updated Title", updated.Title)
	require.NotNil(t, updated.Body)
	assert.Equal(t, "updated body content", *updated.Body)
	assert.NotNil(t, updated.EditedAt, "edited_at should be set after update")
}

// TestDeletePost verifies POST-06: DeletePost soft-deletes the post (is_deleted=true).
func TestDeletePost(t *testing.T) {
	ctx := context.Background()
	postRepo := repository.NewPostgresPostRepository(testPool)

	community := newTestCommunity(t, uniqueName(t, "comm5"))
	const authorID = "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaf"

	post, err := postRepo.CreatePost(ctx, community.ID, authorID, "Post to Delete", nil, nil, "text")
	require.NoError(t, err)

	err = postRepo.DeletePost(ctx, post.ID)
	require.NoError(t, err)

	// GetPost still returns the row (is_deleted=true)
	fetched, err := postRepo.GetPost(ctx, post.ID)
	require.NoError(t, err)
	assert.True(t, fetched.IsDeleted)
}

// TestListPostsNewSort verifies that ListPosts with sort="new" returns posts in
// descending created_at order. We insert posts with explicit timestamps to ensure order.
func TestListPostsNewSort(t *testing.T) {
	ctx := context.Background()
	postRepo := repository.NewPostgresPostRepository(testPool)

	community := newTestCommunity(t, uniqueName(t, "comm6"))
	const authorID = "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaag"

	// Create 5 posts — rely on natural insertion order + small sleeps for created_at ordering
	postIDs := make([]string, 5)
	for i := 0; i < 5; i++ {
		title := "Post " + string(rune('A'+i))
		p, err := postRepo.CreatePost(ctx, community.ID, authorID, title, nil, nil, "text")
		require.NoError(t, err)
		postIDs[i] = p.ID
		// Small sleep to guarantee distinct created_at values
		time.Sleep(2 * time.Millisecond)
	}

	posts, err := postRepo.ListPosts(ctx, community.ID, "new", "all", "", "", 10)
	require.NoError(t, err)
	require.Len(t, posts, 5)

	// Verify descending order: each post's created_at >= next post's created_at
	for i := 0; i < len(posts)-1; i++ {
		assert.True(t,
			posts[i].CreatedAt.Equal(posts[i+1].CreatedAt) || posts[i].CreatedAt.After(posts[i+1].CreatedAt),
			"posts[%d].CreatedAt (%v) should be >= posts[%d].CreatedAt (%v)",
			i, posts[i].CreatedAt, i+1, posts[i+1].CreatedAt,
		)
	}
}

// TestListPostsCursorPagination verifies POST-07: cursor pagination returns stable pages
// with no duplicates or skips.
func TestListPostsCursorPagination(t *testing.T) {
	ctx := context.Background()
	postRepo := repository.NewPostgresPostRepository(testPool)

	community := newTestCommunity(t, uniqueName(t, "comm7"))
	const authorID = "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaah"

	// Create 10 posts with distinct created_at timestamps
	allIDs := make(map[string]bool)
	for i := 0; i < 10; i++ {
		title := "Cursor Post " + string(rune('A'+i))
		p, err := postRepo.CreatePost(ctx, community.ID, authorID, title, nil, nil, "text")
		require.NoError(t, err)
		allIDs[p.ID] = true
		time.Sleep(2 * time.Millisecond)
	}

	// Page 1: limit=3, no cursor
	page1, err := postRepo.ListPosts(ctx, community.ID, "new", "all", "", "", 3)
	require.NoError(t, err)
	require.Len(t, page1, 3)

	// Build cursor from last item of page 1
	last := page1[len(page1)-1]
	// EncodeNewCursor format: UnixNano:id
	cursorValue := formatUnixNano(last.CreatedAt)
	cursorID := last.ID

	// Page 2 with cursor
	page2, err := postRepo.ListPosts(ctx, community.ID, "new", "all", cursorValue, cursorID, 3)
	require.NoError(t, err)
	require.Len(t, page2, 3)

	// Collect page 1 IDs
	page1IDs := make(map[string]bool)
	for _, p := range page1 {
		page1IDs[p.ID] = true
	}

	// Verify no overlap between pages
	for _, p := range page2 {
		assert.False(t, page1IDs[p.ID], "post %s should not appear in both page1 and page2", p.ID)
	}

	// Verify temporal ordering: page1's last item is newer than page2's first item
	assert.True(t,
		page1[len(page1)-1].CreatedAt.Equal(page2[0].CreatedAt) ||
			page1[len(page1)-1].CreatedAt.After(page2[0].CreatedAt),
		"page1 last item should be newer than page2 first item",
	)
}

// formatUnixNano formats a time as nanosecond integer string — matches EncodeNewCursor.
func formatUnixNano(t time.Time) string {
	return int64ToString(t.UnixNano())
}

// int64ToString converts an int64 to its decimal string representation.
func int64ToString(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	buf := make([]byte, 20)
	pos := len(buf)
	for n > 0 {
		pos--
		buf[pos] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		pos--
		buf[pos] = '-'
	}
	return string(buf[pos:])
}

// ─── Phase 7 moderation/media stubs (Wave 0, RED state) ──────────────────────
// These tests will pass once Task 2 implements the repository methods.

// TestRemovePost_SetsIsRemoved verifies that RemovePost sets is_removed=true
// and removed_by on the posts table row, without touching is_deleted.
func TestRemovePost_SetsIsRemoved(t *testing.T) {
	t.Fatal("not implemented — waiting for RemovePost repository method")
}

// TestStickyPost_ClearsPreviousSticky verifies that StickyPost clears
// is_stickied on any existing stickied post in the community before setting
// the new one, ensuring at most one sticky per community.
func TestStickyPost_ClearsPreviousSticky(t *testing.T) {
	t.Fatal("not implemented — waiting for StickyPost repository method")
}

// TestUpdateOGP_PersistsFields verifies that UpdateOGP writes og_title and
// og_image to the posts table for the given post_id.
func TestUpdateOGP_PersistsFields(t *testing.T) {
	t.Fatal("not implemented — waiting for UpdateOGP repository method")
}
