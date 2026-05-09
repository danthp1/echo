package service_test

import (
	"context"
	"testing"
	"time"

	authv1 "github.com/dthoesen/reddit-clone/gen/go/auth/v1"
	commentsv1 "github.com/dthoesen/reddit-clone/gen/go/comments/v1"
	"github.com/dthoesen/reddit-clone/services/posts/internal/repository"
	"github.com/dthoesen/reddit-clone/services/posts/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// ─── Mock AuthServiceClient ───────────────────────────────────────────────────
// Only GetUser is exercised by ProfilesServer; other methods return unimplemented.

type mockAuthServiceClient struct {
	mock.Mock
}

func (m *mockAuthServiceClient) Register(ctx context.Context, in *authv1.RegisterRequest, opts ...grpc.CallOption) (*authv1.RegisterResponse, error) {
	return nil, status.Error(codes.Unimplemented, "not used in tests")
}

func (m *mockAuthServiceClient) Login(ctx context.Context, in *authv1.LoginRequest, opts ...grpc.CallOption) (*authv1.LoginResponse, error) {
	return nil, status.Error(codes.Unimplemented, "not used in tests")
}

func (m *mockAuthServiceClient) Logout(ctx context.Context, in *authv1.LogoutRequest, opts ...grpc.CallOption) (*authv1.LogoutResponse, error) {
	return nil, status.Error(codes.Unimplemented, "not used in tests")
}

func (m *mockAuthServiceClient) RefreshToken(ctx context.Context, in *authv1.RefreshTokenRequest, opts ...grpc.CallOption) (*authv1.RefreshTokenResponse, error) {
	return nil, status.Error(codes.Unimplemented, "not used in tests")
}

func (m *mockAuthServiceClient) ValidateToken(ctx context.Context, in *authv1.ValidateTokenRequest, opts ...grpc.CallOption) (*authv1.ValidateTokenResponse, error) {
	return nil, status.Error(codes.Unimplemented, "not used in tests")
}

func (m *mockAuthServiceClient) GetUser(ctx context.Context, in *authv1.GetUserRequest, opts ...grpc.CallOption) (*authv1.GetUserResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*authv1.GetUserResponse), args.Error(1)
}

// ─── Helper ───────────────────────────────────────────────────────────────────

func newProfilesServer(postRepo repository.PostRepository, commentRepo repository.CommentsRepository, authClient authv1.AuthServiceClient) *service.ProfilesServer {
	return service.NewProfilesServer(postRepo, commentRepo, authClient, zap.NewNop())
}

// fakeProfileComment creates a comment record for profile tests.
// Using a distinct name to avoid conflict with fakeComment in comments_service_test.go.
func fakeProfileComment(id, postID, authorID, body string) *repository.Comment {
	return &repository.Comment{
		ID:        id,
		PostID:    postID,
		AuthorID:  authorID,
		Body:      body,
		Upvotes:   0,
		Downvotes: 0,
		Score:     0,
		Depth:     0,
		IsDeleted: false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

// ─── GetUserProfile tests ──────────────────────────────────────────────────────

// TestGetUserProfileSuccess verifies karma aggregation and auth service enrichment (PROF-01).
func TestGetUserProfileSuccess(t *testing.T) {
	postMock := new(mockPostRepository)
	commentMock := new(mockCommentsRepository)
	authMock := new(mockAuthServiceClient)

	const userID = "user-profile-uuid-1"
	fixedTime := time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)

	postMock.On("GetPostKarma", mock.Anything, userID).Return(42, nil)
	commentMock.On("GetCommentKarma", mock.Anything, userID).Return(15, nil)
	authMock.On("GetUser", mock.Anything, &authv1.GetUserRequest{UserId: userID}).
		Return(&authv1.GetUserResponse{
			UserId:    userID,
			Username:  "testuser",
			CreatedAt: timestamppb.New(fixedTime),
		}, nil)

	srv := newProfilesServer(postMock, commentMock, authMock)
	resp, err := srv.GetUserProfile(context.Background(), &commentsv1.GetUserProfileRequest{
		UserId: userID,
	})

	require.NoError(t, err)
	assert.Equal(t, userID, resp.GetUserId())
	assert.Equal(t, "testuser", resp.GetUsername())
	assert.Equal(t, int32(42), resp.GetPostKarma())
	assert.Equal(t, int32(15), resp.GetCommentKarma())
	require.NotNil(t, resp.GetCreatedAt())
	assert.Equal(t, fixedTime.UTC(), resp.GetCreatedAt().AsTime().UTC())
}

// TestGetUserProfileAuthUnavailable verifies T-04-11: graceful degradation when auth is down.
// Karma values are still returned; username is empty and created_at is nil.
func TestGetUserProfileAuthUnavailable(t *testing.T) {
	postMock := new(mockPostRepository)
	commentMock := new(mockCommentsRepository)
	authMock := new(mockAuthServiceClient)

	const userID = "user-profile-uuid-2"

	postMock.On("GetPostKarma", mock.Anything, userID).Return(10, nil)
	commentMock.On("GetCommentKarma", mock.Anything, userID).Return(5, nil)
	authMock.On("GetUser", mock.Anything, &authv1.GetUserRequest{UserId: userID}).
		Return(nil, status.Error(codes.Unavailable, "auth service down"))

	srv := newProfilesServer(postMock, commentMock, authMock)
	resp, err := srv.GetUserProfile(context.Background(), &commentsv1.GetUserProfileRequest{
		UserId: userID,
	})

	// Auth failure must NOT propagate — profile still succeeds
	require.NoError(t, err)
	assert.Equal(t, int32(10), resp.GetPostKarma())
	assert.Equal(t, int32(5), resp.GetCommentKarma())
	assert.Equal(t, "", resp.GetUsername()) // gracefully empty
}

// TestGetUserProfileMissingUserID verifies that empty user_id returns codes.InvalidArgument.
func TestGetUserProfileMissingUserID(t *testing.T) {
	postMock := new(mockPostRepository)
	commentMock := new(mockCommentsRepository)
	authMock := new(mockAuthServiceClient)

	srv := newProfilesServer(postMock, commentMock, authMock)
	_, err := srv.GetUserProfile(context.Background(), &commentsv1.GetUserProfileRequest{
		UserId: "",
	})

	require.Error(t, err)
	assert.Equal(t, codes.InvalidArgument, status.Code(err))
}

// ─── ListUserPosts tests ───────────────────────────────────────────────────────

// TestListUserPostsSuccess verifies PROF-02: user's posts are returned (no pagination).
func TestListUserPostsSuccess(t *testing.T) {
	postMock := new(mockPostRepository)
	commentMock := new(mockCommentsRepository)
	authMock := new(mockAuthServiceClient)

	const userID = "user-posts-uuid-1"
	posts := []*repository.Post{
		fakePost("p1", "comm-1", userID, "Post 1"),
		fakePost("p2", "comm-1", userID, "Post 2"),
		fakePost("p3", "comm-1", userID, "Post 3"),
	}

	// Limit 25 → service requests 26 (25+1 for has_more detection)
	postMock.On("ListUserPosts", mock.Anything, userID, "", "", 26).Return(posts, nil)

	srv := newProfilesServer(postMock, commentMock, authMock)
	resp, err := srv.ListUserPosts(context.Background(), &commentsv1.ListUserPostsRequest{
		UserId: userID,
		Limit:  25,
	})

	require.NoError(t, err)
	assert.Len(t, resp.GetPosts(), 3)
	assert.False(t, resp.GetHasMore())
	assert.Equal(t, "", resp.GetNextCursor())
}

// TestListUserPostsPagination verifies cursor pagination with has_more=true.
func TestListUserPostsPagination(t *testing.T) {
	postMock := new(mockPostRepository)
	commentMock := new(mockCommentsRepository)
	authMock := new(mockAuthServiceClient)

	const userID = "user-posts-uuid-2"
	const limit = 3

	// Return limit+1 posts to trigger has_more
	extraPosts := make([]*repository.Post, limit+1)
	for i := range extraPosts {
		id := "post-" + string(rune('A'+i))
		extraPosts[i] = fakePost(id, "comm-1", userID, "Post "+string(rune('A'+i)))
		extraPosts[i].CreatedAt = time.Now().Add(-time.Duration(i) * time.Second)
	}

	postMock.On("ListUserPosts", mock.Anything, userID, "", "", limit+1).Return(extraPosts, nil)

	srv := newProfilesServer(postMock, commentMock, authMock)
	resp, err := srv.ListUserPosts(context.Background(), &commentsv1.ListUserPostsRequest{
		UserId: userID,
		Limit:  int32(limit),
	})

	require.NoError(t, err)
	// Response is trimmed to limit
	assert.Len(t, resp.GetPosts(), limit)
	assert.True(t, resp.GetHasMore())
	assert.NotEmpty(t, resp.GetNextCursor())
}

// TestListUserPostsMissingUserID verifies that empty user_id returns codes.InvalidArgument.
func TestListUserPostsMissingUserID(t *testing.T) {
	postMock := new(mockPostRepository)
	commentMock := new(mockCommentsRepository)
	authMock := new(mockAuthServiceClient)

	srv := newProfilesServer(postMock, commentMock, authMock)
	_, err := srv.ListUserPosts(context.Background(), &commentsv1.ListUserPostsRequest{
		UserId: "",
	})

	require.Error(t, err)
	assert.Equal(t, codes.InvalidArgument, status.Code(err))
}

// ─── ListUserComments tests ────────────────────────────────────────────────────

// TestListUserCommentsSuccess verifies PROF-03: user's comments are returned (no pagination).
func TestListUserCommentsSuccess(t *testing.T) {
	postMock := new(mockPostRepository)
	commentMock := new(mockCommentsRepository)
	authMock := new(mockAuthServiceClient)

	const userID = "user-comments-uuid-1"
	comments := []*repository.Comment{
		fakeProfileComment("c1", "post-1", userID, "Comment 1"),
		fakeProfileComment("c2", "post-1", userID, "Comment 2"),
	}

	// Limit 25 → service requests 26
	commentMock.On("ListUserComments", mock.Anything, userID, "", "", 26).Return(comments, nil)

	srv := newProfilesServer(postMock, commentMock, authMock)
	resp, err := srv.ListUserComments(context.Background(), &commentsv1.ListUserCommentsRequest{
		UserId: userID,
		Limit:  25,
	})

	require.NoError(t, err)
	assert.Len(t, resp.GetComments(), 2)
	assert.False(t, resp.GetHasMore())
	assert.Equal(t, "", resp.GetNextCursor())
}

// TestListUserCommentsPagination verifies cursor pagination for comments.
func TestListUserCommentsPagination(t *testing.T) {
	postMock := new(mockPostRepository)
	commentMock := new(mockCommentsRepository)
	authMock := new(mockAuthServiceClient)

	const userID = "user-comments-uuid-2"
	const limit = 5

	// Return limit+1 comments to trigger has_more
	extraComments := make([]*repository.Comment, limit+1)
	for i := range extraComments {
		id := "comment-" + string(rune('A'+i))
		extraComments[i] = fakeProfileComment(id, "post-1", userID, "Comment "+string(rune('A'+i)))
		extraComments[i].CreatedAt = time.Now().Add(-time.Duration(i) * time.Second)
	}

	commentMock.On("ListUserComments", mock.Anything, userID, "", "", limit+1).Return(extraComments, nil)

	srv := newProfilesServer(postMock, commentMock, authMock)
	resp, err := srv.ListUserComments(context.Background(), &commentsv1.ListUserCommentsRequest{
		UserId: userID,
		Limit:  int32(limit),
	})

	require.NoError(t, err)
	assert.Len(t, resp.GetComments(), limit)
	assert.True(t, resp.GetHasMore())
	assert.NotEmpty(t, resp.GetNextCursor())
}

// TestListUserCommentsMissingUserID verifies that empty user_id returns codes.InvalidArgument.
func TestListUserCommentsMissingUserID(t *testing.T) {
	postMock := new(mockPostRepository)
	commentMock := new(mockCommentsRepository)
	authMock := new(mockAuthServiceClient)

	srv := newProfilesServer(postMock, commentMock, authMock)
	_, err := srv.ListUserComments(context.Background(), &commentsv1.ListUserCommentsRequest{
		UserId: "",
	})

	require.Error(t, err)
	assert.Equal(t, codes.InvalidArgument, status.Code(err))
}
