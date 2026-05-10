package service_test

import (
	"context"
	"testing"
	"time"

	commentsv1 "github.com/dthoesen/reddit-clone/gen/go/comments/v1"
	"github.com/dthoesen/reddit-clone/services/posts/internal/repository"
	"github.com/dthoesen/reddit-clone/services/posts/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ─── Mock CommentsRepository ──────────────────────────────────────────────────

type mockCommentsRepository struct {
	mock.Mock
}

func (m *mockCommentsRepository) CreateComment(ctx context.Context, postID string, parentCommentID *string, authorID, body string, depth int) (*repository.Comment, error) {
	args := m.Called(ctx, postID, parentCommentID, authorID, body, depth)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.Comment), args.Error(1)
}

func (m *mockCommentsRepository) GetComment(ctx context.Context, commentID string) (*repository.Comment, error) {
	args := m.Called(ctx, commentID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.Comment), args.Error(1)
}

func (m *mockCommentsRepository) GetCommentTree(ctx context.Context, postID string) ([]*repository.Comment, error) {
	args := m.Called(ctx, postID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.Comment), args.Error(1)
}

func (m *mockCommentsRepository) UpdateComment(ctx context.Context, commentID, body string) (*repository.Comment, error) {
	args := m.Called(ctx, commentID, body)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.Comment), args.Error(1)
}

func (m *mockCommentsRepository) DeleteComment(ctx context.Context, commentID string) error {
	args := m.Called(ctx, commentID)
	return args.Error(0)
}

func (m *mockCommentsRepository) ListUserComments(ctx context.Context, userID, cursorValue, cursorID string, limit int) ([]*repository.Comment, error) {
	args := m.Called(ctx, userID, cursorValue, cursorID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.Comment), args.Error(1)
}

func (m *mockCommentsRepository) GetCommentKarma(ctx context.Context, userID string) (int, error) {
	args := m.Called(ctx, userID)
	return args.Int(0), args.Error(1)
}

// ─── Mock PostRepository ──────────────────────────────────────────────────────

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

// ─── Test helpers ─────────────────────────────────────────────────────────────

// newCommentsServer creates a CommentsServer with a stub PostRepository for tests
// that do not exercise the event enrichment path. The stub returns a dummy post
// with AuthorID="post-author-stub" so GetPost calls in CreateComment succeed.
func newCommentsServer(commentRepo repository.CommentsRepository) *service.CommentsServer {
	postMock := new(mockPostRepository)
	postMock.On("GetPost", mock.Anything, mock.AnythingOfType("string")).
		Return(&repository.Post{ID: "stub-post-id", AuthorID: "post-author-stub"}, nil)
	return service.NewCommentsServer(commentRepo, postMock, newNoopProducer(), zap.NewNop())
}

func fakeComment(id, postID, authorID string, depth int) *repository.Comment {
	return &repository.Comment{
		ID:        id,
		PostID:    postID,
		AuthorID:  authorID,
		Body:      "test comment body",
		Depth:     depth,
		IsDeleted: false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

// ─── CreateComment tests ──────────────────────────────────────────────────────

// TestCreateCommentTopLevel verifies COMM-C-01: creating a top-level comment (depth=0) succeeds.
func TestCreateCommentTopLevel(t *testing.T) {
	commentMock := new(mockCommentsRepository)
	srv := newCommentsServer(commentMock)

	const userID = "user-uuid-1"
	const postID = "post-uuid-1"
	comment := fakeComment("comment-uuid-1", postID, userID, 0)

	commentMock.On("CreateComment", mock.Anything, postID, (*string)(nil), userID, "top level comment", 0).
		Return(comment, nil)

	resp, err := srv.CreateComment(authCtx(userID), &commentsv1.CreateCommentRequest{
		PostId: postID,
		Body:   "top level comment",
	})

	require.NoError(t, err)
	assert.Equal(t, "comment-uuid-1", resp.GetComment().GetId())
	assert.Equal(t, int32(0), resp.GetComment().GetDepth())
}

// TestCreateCommentReply verifies COMM-C-02: replying to a depth-3 parent produces depth=4.
func TestCreateCommentReply(t *testing.T) {
	commentMock := new(mockCommentsRepository)
	srv := newCommentsServer(commentMock)

	const userID = "user-uuid-2"
	const postID = "post-uuid-2"
	const parentID = "parent-uuid-2"

	parent := fakeComment(parentID, postID, "other-user", 3)
	reply := fakeComment("reply-uuid-2", postID, userID, 4)
	parentIDPtr := parentID

	commentMock.On("GetComment", mock.Anything, parentID).Return(parent, nil)
	commentMock.On("CreateComment", mock.Anything, postID, &parentIDPtr, userID, "reply body", 4).
		Return(reply, nil)

	resp, err := srv.CreateComment(authCtx(userID), &commentsv1.CreateCommentRequest{
		PostId:          postID,
		ParentCommentId: parentID,
		Body:            "reply body",
	})

	require.NoError(t, err)
	assert.Equal(t, int32(4), resp.GetComment().GetDepth())
}

// TestCreateCommentDepthExceeded verifies T-04-04: parent at depth 8 returns InvalidArgument.
func TestCreateCommentDepthExceeded(t *testing.T) {
	commentMock := new(mockCommentsRepository)
	srv := newCommentsServer(commentMock)

	const userID = "user-uuid-3"
	const postID = "post-uuid-3"
	const parentID = "deep-parent-uuid"

	deepParent := fakeComment(parentID, postID, "other-user", 8)
	commentMock.On("GetComment", mock.Anything, parentID).Return(deepParent, nil)

	_, err := srv.CreateComment(authCtx(userID), &commentsv1.CreateCommentRequest{
		PostId:          postID,
		ParentCommentId: parentID,
		Body:            "too deep reply",
	})

	require.Error(t, err)
	assert.Equal(t, codes.InvalidArgument, status.Code(err))
	assert.Contains(t, err.Error(), "maximum comment depth reached")
}

// TestCreateCommentUnauthenticated verifies that requests without x-user-id return Unauthenticated.
func TestCreateCommentUnauthenticated(t *testing.T) {
	commentMock := new(mockCommentsRepository)
	srv := newCommentsServer(commentMock)

	_, err := srv.CreateComment(context.Background(), &commentsv1.CreateCommentRequest{
		PostId: "post-uuid",
		Body:   "unauthenticated comment",
	})

	require.Error(t, err)
	assert.Equal(t, codes.Unauthenticated, status.Code(err))
}

// ─── UpdateComment tests ──────────────────────────────────────────────────────

// TestUpdateCommentSuccess verifies COMM-C-03: author can update their own comment.
func TestUpdateCommentSuccess(t *testing.T) {
	commentMock := new(mockCommentsRepository)
	srv := newCommentsServer(commentMock)

	const userID = "author-uuid-4"
	const commentID = "comment-uuid-4"

	existing := fakeComment(commentID, "post-uuid", userID, 0)
	editedAt := time.Now()
	updated := &repository.Comment{
		ID:        commentID,
		PostID:    "post-uuid",
		AuthorID:  userID,
		Body:      "updated body",
		Depth:     0,
		EditedAt:  &editedAt,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	commentMock.On("GetComment", mock.Anything, commentID).Return(existing, nil)
	commentMock.On("UpdateComment", mock.Anything, commentID, "updated body").Return(updated, nil)

	resp, err := srv.UpdateComment(authCtx(userID), &commentsv1.UpdateCommentRequest{
		CommentId: commentID,
		Body:      "updated body",
	})

	require.NoError(t, err)
	assert.Equal(t, "updated body", resp.GetComment().GetBody())
	assert.NotNil(t, resp.GetComment().GetEditedAt())
}

// TestUpdateCommentNotAuthor verifies T-04-03: non-author receives PermissionDenied on update.
func TestUpdateCommentNotAuthor(t *testing.T) {
	commentMock := new(mockCommentsRepository)
	srv := newCommentsServer(commentMock)

	const authorID = "real-author-uuid"
	const otherUserID = "other-user-uuid"
	const commentID = "comment-uuid-5"

	comment := fakeComment(commentID, "post-uuid", authorID, 0)
	commentMock.On("GetComment", mock.Anything, commentID).Return(comment, nil)

	_, err := srv.UpdateComment(authCtx(otherUserID), &commentsv1.UpdateCommentRequest{
		CommentId: commentID,
		Body:      "hacked body",
	})

	require.Error(t, err)
	assert.Equal(t, codes.PermissionDenied, status.Code(err))
}

// ─── DeleteComment tests ──────────────────────────────────────────────────────

// TestDeleteCommentSuccess verifies COMM-C-04: author can delete their own comment.
func TestDeleteCommentSuccess(t *testing.T) {
	commentMock := new(mockCommentsRepository)
	srv := newCommentsServer(commentMock)

	const userID = "del-author-uuid"
	const commentID = "comment-uuid-6"

	comment := fakeComment(commentID, "post-uuid", userID, 0)
	commentMock.On("GetComment", mock.Anything, commentID).Return(comment, nil)
	commentMock.On("DeleteComment", mock.Anything, commentID).Return(nil)

	resp, err := srv.DeleteComment(authCtx(userID), &commentsv1.DeleteCommentRequest{
		CommentId: commentID,
	})

	require.NoError(t, err)
	assert.NotNil(t, resp)
	commentMock.AssertCalled(t, "DeleteComment", mock.Anything, commentID)
}

// TestDeleteCommentNotAuthor verifies T-04-03: non-author receives PermissionDenied on delete.
func TestDeleteCommentNotAuthor(t *testing.T) {
	commentMock := new(mockCommentsRepository)
	srv := newCommentsServer(commentMock)

	const authorID = "real-del-author"
	const otherUserID = "hacker-uuid"
	const commentID = "comment-uuid-7"

	comment := fakeComment(commentID, "post-uuid", authorID, 0)
	commentMock.On("GetComment", mock.Anything, commentID).Return(comment, nil)

	_, err := srv.DeleteComment(authCtx(otherUserID), &commentsv1.DeleteCommentRequest{
		CommentId: commentID,
	})

	require.Error(t, err)
	assert.Equal(t, codes.PermissionDenied, status.Code(err))
	commentMock.AssertNotCalled(t, "DeleteComment", mock.Anything, mock.Anything)
}

// ─── GetCommentTree tests ─────────────────────────────────────────────────────

// TestGetCommentTreeSortBest verifies that top-level comments are sorted by BestScore DESC.
func TestGetCommentTreeSortBest(t *testing.T) {
	commentMock := new(mockCommentsRepository)
	srv := newCommentsServer(commentMock)

	const postID = "post-uuid-tree"

	// Two top-level comments with different BestScores
	c1 := fakeComment("comment-A", postID, "user-A", 0)
	c1.BestScore = 0.5 // lower
	c2 := fakeComment("comment-B", postID, "user-B", 0)
	c2.BestScore = 2.0 // higher — should come first

	commentMock.On("GetCommentTree", mock.Anything, postID).Return([]*repository.Comment{c1, c2}, nil)

	resp, err := srv.GetCommentTree(context.Background(), &commentsv1.GetCommentTreeRequest{
		PostId: postID,
		Sort:   commentsv1.CommentSortOrder_COMMENT_SORT_ORDER_BEST,
	})

	require.NoError(t, err)
	require.Len(t, resp.GetComments(), 2)
	// c2 (BestScore=2.0) should appear first
	assert.Equal(t, "comment-B", resp.GetComments()[0].GetId())
	assert.Equal(t, "comment-A", resp.GetComments()[1].GetId())
}
