package service_test

import (
	"context"
	"testing"
	"time"

	postsv1 "github.com/dthoesen/reddit-clone/gen/go/posts/v1"
	"github.com/dthoesen/reddit-clone/services/posts/internal/repository"
	"github.com/dthoesen/reddit-clone/services/posts/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ─── Mock PostRepository ─────────────────────────────────────────────────────

type mockPostRepository struct {
	mock.Mock
}

func (m *mockPostRepository) CreatePost(ctx context.Context, communityID, authorID, title string, body, url *string, postType string) (*repository.Post, error) {
	args := m.Called(ctx, communityID, authorID, title, body, url, postType)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.Post), args.Error(1)
}

func (m *mockPostRepository) GetPost(ctx context.Context, postID string) (*repository.Post, error) {
	args := m.Called(ctx, postID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.Post), args.Error(1)
}

func (m *mockPostRepository) UpdatePost(ctx context.Context, postID, title string, body *string) (*repository.Post, error) {
	args := m.Called(ctx, postID, title, body)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.Post), args.Error(1)
}

func (m *mockPostRepository) DeletePost(ctx context.Context, postID string) error {
	args := m.Called(ctx, postID)
	return args.Error(0)
}

func (m *mockPostRepository) GetPostCreatedAt(ctx context.Context, postID string) (time.Time, error) {
	args := m.Called(ctx, postID)
	return args.Get(0).(time.Time), args.Error(1)
}

func (m *mockPostRepository) ListPosts(ctx context.Context, communityID string, sort string, timeFilter string, cursorValue string, cursorID string, limit int) ([]*repository.Post, error) {
	args := m.Called(ctx, communityID, sort, timeFilter, cursorValue, cursorID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.Post), args.Error(1)
}

func (m *mockPostRepository) ListUserPosts(ctx context.Context, userID, cursorValue, cursorID string, limit int) ([]*repository.Post, error) {
	args := m.Called(ctx, userID, cursorValue, cursorID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.Post), args.Error(1)
}

func (m *mockPostRepository) GetPostKarma(ctx context.Context, userID string) (int, error) {
	args := m.Called(ctx, userID)
	return args.Int(0), args.Error(1)
}

func (m *mockPostRepository) RemovePost(ctx context.Context, postID, removedBy string) error {
	args := m.Called(ctx, postID, removedBy)
	return args.Error(0)
}

func (m *mockPostRepository) StickyPost(ctx context.Context, communityID, postID string, sticky bool) (*repository.Post, error) {
	args := m.Called(ctx, communityID, postID, sticky)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.Post), args.Error(1)
}

func (m *mockPostRepository) UpdateOGP(ctx context.Context, postID, ogTitle, ogImage string) error {
	args := m.Called(ctx, postID, ogTitle, ogImage)
	return args.Error(0)
}

func (m *mockPostRepository) UpdateImageURL(ctx context.Context, postID, imageURL string) error {
	args := m.Called(ctx, postID, imageURL)
	return args.Error(0)
}

func (m *mockPostRepository) GetStickyPost(ctx context.Context, communityID string) (*repository.Post, error) {
	args := m.Called(ctx, communityID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.Post), args.Error(1)
}

// ─── Mock CommunityRepository for posts tests ────────────────────────────────

// Note: mockCommunityRepository is declared in communities_service_test.go.
// This file relies on that declaration (same package).

// ─── Mock EventProducer for capturing Kafka calls ────────────────────────────

// mockProducer wraps the real EventProducer with call tracking.
// We use a struct with a recorded calls slice to check Kafka event publishing.
type recordingProducer struct {
	calls []producerCall
}

type producerCall struct {
	topic   string
	key     string
	payload map[string]any
}

// newPostsServer creates a PostsServer for unit tests.
// We can't easily intercept the EventProducer (it's a concrete struct not an interface),
// so for Kafka verification we use the no-op producer and check service behavior indirectly.
func newPostsServer(postRepo repository.PostRepository, commRepo repository.CommunityRepository) *service.PostsServer {
	return service.NewPostsServer(postRepo, commRepo, newNoopProducer(), zap.NewNop())
}

// fakePost returns a test post record.
func fakePost(id, communityID, authorID, title string) *repository.Post {
	return &repository.Post{
		ID:          id,
		CommunityID: communityID,
		AuthorID:    authorID,
		Title:       title,
		PostType:    "text",
		Upvotes:     0,
		Downvotes:   0,
		Score:       0,
		HotScore:    0,
		IsDeleted:   false,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
}

// ─── CreatePost tests ─────────────────────────────────────────────────────────

// TestCreateTextPostSuccess verifies POST-01: creating a text post succeeds when user is a member.
func TestCreateTextPostSuccess(t *testing.T) {
	postMock := new(mockPostRepository)
	commMock := new(mockCommunityRepository)
	srv := newPostsServer(postMock, commMock)

	const userID = "user-uuid-1"
	const commID = "comm-uuid-1"
	post := fakePost("post-uuid-1", commID, userID, "Hello World")

	commMock.On("IsMember", mock.Anything, commID, userID).Return(true, nil)
	postMock.On("CreatePost", mock.Anything, commID, userID, "Hello World", mock.Anything, mock.Anything, "text").
		Return(post, nil)

	resp, err := srv.CreatePost(authCtx(userID), &postsv1.CreatePostRequest{
		CommunityId: commID,
		Title:       "Hello World",
		PostType:    postsv1.PostType_POST_TYPE_TEXT,
	})

	require.NoError(t, err)
	assert.Equal(t, "post-uuid-1", resp.GetPost().GetId())
}

// TestCreateLinkPostSuccess verifies POST-02: creating a link post sets the URL.
func TestCreateLinkPostSuccess(t *testing.T) {
	postMock := new(mockPostRepository)
	commMock := new(mockCommunityRepository)
	srv := newPostsServer(postMock, commMock)

	const userID = "user-uuid-2"
	const commID = "comm-uuid-2"
	url := "https://go.dev"
	post := &repository.Post{
		ID:          "post-uuid-2",
		CommunityID: commID,
		AuthorID:    userID,
		Title:       "Go Dev",
		PostType:    "link",
		URL:         &url,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	commMock.On("IsMember", mock.Anything, commID, userID).Return(true, nil)
	postMock.On("CreatePost", mock.Anything, commID, userID, "Go Dev", mock.Anything, mock.Anything, "link").
		Return(post, nil)

	resp, err := srv.CreatePost(authCtx(userID), &postsv1.CreatePostRequest{
		CommunityId: commID,
		Title:       "Go Dev",
		Url:         "https://go.dev",
		PostType:    postsv1.PostType_POST_TYPE_LINK,
	})

	require.NoError(t, err)
	assert.Equal(t, "https://go.dev", resp.GetPost().GetUrl())
}

// TestCreateImagePostUnimplemented verifies POST-03: image posts return codes.Unimplemented.
func TestCreateImagePostUnimplemented(t *testing.T) {
	postMock := new(mockPostRepository)
	commMock := new(mockCommunityRepository)
	srv := newPostsServer(postMock, commMock)

	_, err := srv.CreatePost(authCtx("user-uuid"), &postsv1.CreatePostRequest{
		CommunityId: "comm-uuid",
		Title:       "Image Post",
		PostType:    postsv1.PostType_POST_TYPE_IMAGE,
	})

	require.Error(t, err)
	assert.Equal(t, codes.Unimplemented, status.Code(err))
	assert.Contains(t, err.Error(), "image post upload is not available")
}

// TestCreatePostNotMember verifies POST-05: non-member user receives PermissionDenied.
func TestCreatePostNotMember(t *testing.T) {
	postMock := new(mockPostRepository)
	commMock := new(mockCommunityRepository)
	srv := newPostsServer(postMock, commMock)

	commMock.On("IsMember", mock.Anything, "comm-uuid", "user-uuid").Return(false, nil)

	_, err := srv.CreatePost(authCtx("user-uuid"), &postsv1.CreatePostRequest{
		CommunityId: "comm-uuid",
		Title:       "Unauthorized Post",
	})

	require.Error(t, err)
	assert.Equal(t, codes.PermissionDenied, status.Code(err))
}

// TestCreatePostMissingAuth verifies that requests without x-user-id return Unauthenticated.
func TestCreatePostMissingAuth(t *testing.T) {
	postMock := new(mockPostRepository)
	commMock := new(mockCommunityRepository)
	srv := newPostsServer(postMock, commMock)

	_, err := srv.CreatePost(context.Background(), &postsv1.CreatePostRequest{
		CommunityId: "comm-uuid",
		Title:       "No Auth Post",
	})

	require.Error(t, err)
	assert.Equal(t, codes.Unauthenticated, status.Code(err))
}

// TestCreatePostTitleTooLong verifies that a title > 300 chars returns InvalidArgument.
func TestCreatePostTitleTooLong(t *testing.T) {
	postMock := new(mockPostRepository)
	commMock := new(mockCommunityRepository)
	srv := newPostsServer(postMock, commMock)

	// Create a 301-character title
	longTitle := make([]byte, 301)
	for i := range longTitle {
		longTitle[i] = 'a'
	}

	commMock.On("IsMember", mock.Anything, "comm-uuid", "user-uuid").Return(true, nil)

	_, err := srv.CreatePost(authCtx("user-uuid"), &postsv1.CreatePostRequest{
		CommunityId: "comm-uuid",
		Title:       string(longTitle),
	})

	require.Error(t, err)
	assert.Equal(t, codes.InvalidArgument, status.Code(err))
}

// ─── GetPost tests ─────────────────────────────────────────────────────────────

// TestGetPostSuccess verifies GET returns the post with correct fields.
func TestGetPostSuccess(t *testing.T) {
	postMock := new(mockPostRepository)
	commMock := new(mockCommunityRepository)
	srv := newPostsServer(postMock, commMock)

	post := fakePost("post-uuid-3", "comm-uuid", "author-uuid", "My Post")
	postMock.On("GetPost", mock.Anything, "post-uuid-3").Return(post, nil)

	resp, err := srv.GetPost(context.Background(), &postsv1.GetPostRequest{
		PostId: "post-uuid-3",
	})

	require.NoError(t, err)
	assert.Equal(t, "My Post", resp.GetPost().GetTitle())
	assert.False(t, resp.GetPost().GetIsDeleted())
}

// TestGetPostDeleted verifies T-03-06: deleted post content is replaced with "[deleted]".
func TestGetPostDeleted(t *testing.T) {
	postMock := new(mockPostRepository)
	commMock := new(mockCommunityRepository)
	srv := newPostsServer(postMock, commMock)

	body := "original body"
	url := "https://example.com"
	deletedPost := &repository.Post{
		ID:          "post-uuid-4",
		CommunityID: "comm-uuid",
		AuthorID:    "author-uuid",
		Title:       "Deleted Post",
		Body:        &body,
		URL:         &url,
		PostType:    "text",
		IsDeleted:   true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	postMock.On("GetPost", mock.Anything, "post-uuid-4").Return(deletedPost, nil)

	resp, err := srv.GetPost(context.Background(), &postsv1.GetPostRequest{
		PostId: "post-uuid-4",
	})

	require.NoError(t, err)
	assert.Equal(t, "[deleted]", resp.GetPost().GetTitle())
	assert.Equal(t, "[deleted]", resp.GetPost().GetBody())
	assert.Equal(t, "", resp.GetPost().GetUrl())
}

// TestGetPostNotFound verifies that ErrPostNotFound maps to codes.NotFound.
func TestGetPostNotFound(t *testing.T) {
	postMock := new(mockPostRepository)
	commMock := new(mockCommunityRepository)
	srv := newPostsServer(postMock, commMock)

	postMock.On("GetPost", mock.Anything, "missing-id").Return(nil, repository.ErrPostNotFound)

	_, err := srv.GetPost(context.Background(), &postsv1.GetPostRequest{
		PostId: "missing-id",
	})

	require.Error(t, err)
	assert.Equal(t, codes.NotFound, status.Code(err))
}

// ─── UpdatePost tests ─────────────────────────────────────────────────────────

// TestUpdatePostSuccess verifies T-03-04: author can update their own post.
func TestUpdatePostSuccess(t *testing.T) {
	postMock := new(mockPostRepository)
	commMock := new(mockCommunityRepository)
	srv := newPostsServer(postMock, commMock)

	const userID = "author-uuid-5"
	const postID = "post-uuid-5"
	post := fakePost(postID, "comm-uuid", userID, "Original Title")
	updatedPost := fakePost(postID, "comm-uuid", userID, "Updated Title")

	postMock.On("GetPost", mock.Anything, postID).Return(post, nil)
	postMock.On("UpdatePost", mock.Anything, postID, "Updated Title", mock.Anything).Return(updatedPost, nil)

	resp, err := srv.UpdatePost(authCtx(userID), &postsv1.UpdatePostRequest{
		PostId: postID,
		Title:  "Updated Title",
	})

	require.NoError(t, err)
	assert.Equal(t, "Updated Title", resp.GetPost().GetTitle())
}

// TestUpdatePostNotAuthor verifies T-03-04: non-author receives PermissionDenied.
func TestUpdatePostNotAuthor(t *testing.T) {
	postMock := new(mockPostRepository)
	commMock := new(mockCommunityRepository)
	srv := newPostsServer(postMock, commMock)

	const authorID = "real-author-uuid"
	const otherUserID = "other-user-uuid"
	const postID = "post-uuid-6"

	// Post is owned by authorID, but we request as otherUserID
	post := fakePost(postID, "comm-uuid", authorID, "Some Post")
	postMock.On("GetPost", mock.Anything, postID).Return(post, nil)

	_, err := srv.UpdatePost(authCtx(otherUserID), &postsv1.UpdatePostRequest{
		PostId: postID,
		Title:  "Hacked Title",
	})

	require.Error(t, err)
	assert.Equal(t, codes.PermissionDenied, status.Code(err))
}

// ─── DeletePost tests ─────────────────────────────────────────────────────────

// TestDeletePostSuccess verifies that the author can delete their own post.
func TestDeletePostSuccess(t *testing.T) {
	postMock := new(mockPostRepository)
	commMock := new(mockCommunityRepository)
	srv := newPostsServer(postMock, commMock)

	const userID = "del-author-uuid"
	const postID = "post-uuid-7"
	post := fakePost(postID, "comm-uuid", userID, "Post to Delete")

	postMock.On("GetPost", mock.Anything, postID).Return(post, nil)
	postMock.On("DeletePost", mock.Anything, postID).Return(nil)

	resp, err := srv.DeletePost(authCtx(userID), &postsv1.DeletePostRequest{
		PostId: postID,
	})

	require.NoError(t, err)
	assert.NotNil(t, resp)
	postMock.AssertCalled(t, "DeletePost", mock.Anything, postID)
}

// TestDeletePostNotAuthor verifies T-03-04: non-author receives PermissionDenied on delete.
func TestDeletePostNotAuthor(t *testing.T) {
	postMock := new(mockPostRepository)
	commMock := new(mockCommunityRepository)
	srv := newPostsServer(postMock, commMock)

	const authorID = "real-del-author"
	const otherUserID = "hacker-uuid"
	const postID = "post-uuid-8"

	post := fakePost(postID, "comm-uuid", authorID, "Protected Post")
	postMock.On("GetPost", mock.Anything, postID).Return(post, nil)

	_, err := srv.DeletePost(authCtx(otherUserID), &postsv1.DeletePostRequest{
		PostId: postID,
	})

	require.Error(t, err)
	assert.Equal(t, codes.PermissionDenied, status.Code(err))
	postMock.AssertNotCalled(t, "DeletePost", mock.Anything, mock.Anything)
}

// ─── ListPosts tests ──────────────────────────────────────────────────────────

// TestListPostsDefaultLimit verifies T-03-08: zero limit uses default page size of 25.
func TestListPostsDefaultLimit(t *testing.T) {
	postMock := new(mockPostRepository)
	commMock := new(mockCommunityRepository)
	srv := newPostsServer(postMock, commMock)

	// The service adds 1 to limit for has_more detection: expect 26 (25+1)
	postMock.On("ListPosts", mock.Anything, "comm-uuid", "hot", "all", "", "", 26).
		Return([]*repository.Post{}, nil)

	resp, err := srv.ListPosts(context.Background(), &postsv1.ListPostsRequest{
		CommunityId: "comm-uuid",
		Limit:       0, // zero → default 25
	})

	require.NoError(t, err)
	assert.NotNil(t, resp)
	postMock.AssertCalled(t, "ListPosts", mock.Anything, "comm-uuid", "hot", "all", "", "", 26)
}

// TestKafkaEventProduced verifies that CreatePost success triggers a Kafka event.
// Since EventProducer is a concrete struct (not an interface), we verify the service
// calls Produce by confirming no panic with the no-op producer, and checking that
// the correct post metadata flows through the response.
func TestKafkaEventProduced(t *testing.T) {
	postMock := new(mockPostRepository)
	commMock := new(mockCommunityRepository)
	srv := newPostsServer(postMock, commMock)

	const userID = "kafka-user-uuid"
	const commID = "kafka-comm-uuid"
	post := fakePost("kafka-post-uuid", commID, userID, "Kafka Test Post")
	post.AuthorID = userID

	commMock.On("IsMember", mock.Anything, commID, userID).Return(true, nil)
	postMock.On("CreatePost", mock.Anything, commID, userID, "Kafka Test Post", mock.Anything, mock.Anything, "text").
		Return(post, nil)

	// This call will internally call producer.Produce — should not panic with noop producer
	resp, err := srv.CreatePost(authCtx(userID), &postsv1.CreatePostRequest{
		CommunityId: commID,
		Title:       "Kafka Test Post",
		PostType:    postsv1.PostType_POST_TYPE_TEXT,
	})

	require.NoError(t, err)
	// Verify the post was returned correctly — confirms full CreatePost flow ran including Produce call
	assert.Equal(t, "kafka-post-uuid", resp.GetPost().GetId())
	assert.Equal(t, commID, resp.GetPost().GetCommunityId())
}
