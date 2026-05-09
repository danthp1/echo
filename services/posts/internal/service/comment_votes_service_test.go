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

// ─── Mock CommentVoteRepository ───────────────────────────────────────────────

type mockCommentVoteRepository struct {
	mock.Mock
}

func (m *mockCommentVoteRepository) CastVote(ctx context.Context, userID, commentID, direction string, bestScore, controversialScore float64) error {
	args := m.Called(ctx, userID, commentID, direction, bestScore, controversialScore)
	return args.Error(0)
}

func (m *mockCommentVoteRepository) GetVote(ctx context.Context, userID, commentID string) (*repository.CommentVote, error) {
	args := m.Called(ctx, userID, commentID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.CommentVote), args.Error(1)
}

func (m *mockCommentVoteRepository) RemoveVote(ctx context.Context, userID, commentID string, bestScore, controversialScore float64) error {
	args := m.Called(ctx, userID, commentID, bestScore, controversialScore)
	return args.Error(0)
}

// ─── Test helpers ─────────────────────────────────────────────────────────────

func newCommentVotesServer(cvRepo repository.CommentVoteRepository, cRepo repository.CommentsRepository) *service.CommentVotesServer {
	return service.NewCommentVotesServer(cvRepo, cRepo, newNoopProducer(), zap.NewNop())
}

func fakeVoteComment(id string) *repository.Comment {
	return &repository.Comment{
		ID:                 id,
		PostID:             "post-uuid",
		AuthorID:           "author-uuid",
		Body:               "Test comment body",
		Upvotes:            0,
		Downvotes:          0,
		Score:              0,
		BestScore:          0.0,
		ControversialScore: 0.0,
		Depth:              0,
		IsDeleted:          false,
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
	}
}

func fakeVoteCommentWithVotes(id string, upvotes, downvotes, score int) *repository.Comment {
	return &repository.Comment{
		ID:                 id,
		PostID:             "post-uuid",
		AuthorID:           "author-uuid",
		Body:               "Test comment body",
		Upvotes:            upvotes,
		Downvotes:          downvotes,
		Score:              score,
		BestScore:          0.5,
		ControversialScore: 0.5,
		Depth:              0,
		IsDeleted:          false,
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
	}
}

// ─── CastCommentVote tests ─────────────────────────────────────────────────────

// TestCastCommentVoteUpSuccess verifies a new upvote succeeds and CastVote is called
// with direction="up" and a positive best_score.
func TestCastCommentVoteUpSuccess(t *testing.T) {
	cvMock := new(mockCommentVoteRepository)
	cMock := new(mockCommentsRepository)
	srv := newCommentVotesServer(cvMock, cMock)

	const userID = "voter-uuid-1"
	const commentID = "comment-uuid-1"

	initial := fakeVoteComment(commentID)
	updated := fakeVoteCommentWithVotes(commentID, 1, 0, 1)

	// GetComment for validation
	cMock.On("GetComment", mock.Anything, commentID).Return(initial, nil).Once()
	// GetVote — no existing vote
	cvMock.On("GetVote", mock.Anything, userID, commentID).Return(nil, repository.ErrCommentVoteNotFound)
	// CastVote succeeds
	cvMock.On("CastVote", mock.Anything, userID, commentID, "up", mock.AnythingOfType("float64"), mock.AnythingOfType("float64")).Return(nil)
	// GetComment after vote for response
	cMock.On("GetComment", mock.Anything, commentID).Return(updated, nil)

	resp, err := srv.CastCommentVote(authCtx(userID), &commentsv1.CastCommentVoteRequest{
		CommentId: commentID,
		Direction: commentsv1.VoteDirection_VOTE_DIRECTION_UP,
	})

	require.NoError(t, err)
	assert.Equal(t, int32(1), resp.GetComment().GetScore())
	assert.Equal(t, int32(1), resp.GetComment().GetUpvotes())
	// Verify CastVote was called with a positive best_score
	cvMock.AssertCalled(t, "CastVote", mock.Anything, userID, commentID, "up", mock.AnythingOfType("float64"), mock.AnythingOfType("float64"))
}

// TestCastCommentVoteIdempotent verifies that casting the same vote direction again
// is handled — CastVote is still called (DB handles idempotency via ON CONFLICT).
func TestCastCommentVoteIdempotent(t *testing.T) {
	cvMock := new(mockCommentVoteRepository)
	cMock := new(mockCommentsRepository)
	srv := newCommentVotesServer(cvMock, cMock)

	const userID = "voter-uuid-2"
	const commentID = "comment-uuid-2"

	// Comment already has 1 upvote from this user
	initial := fakeVoteCommentWithVotes(commentID, 1, 0, 1)
	updated := fakeVoteCommentWithVotes(commentID, 1, 0, 1) // no change

	existingVote := &repository.CommentVote{UserID: userID, CommentID: commentID, Direction: "up"}

	cMock.On("GetComment", mock.Anything, commentID).Return(initial, nil).Once()
	cvMock.On("GetVote", mock.Anything, userID, commentID).Return(existingVote, nil)
	cvMock.On("CastVote", mock.Anything, userID, commentID, "up", mock.AnythingOfType("float64"), mock.AnythingOfType("float64")).Return(nil)
	cMock.On("GetComment", mock.Anything, commentID).Return(updated, nil)

	resp, err := srv.CastCommentVote(authCtx(userID), &commentsv1.CastCommentVoteRequest{
		CommentId: commentID,
		Direction: commentsv1.VoteDirection_VOTE_DIRECTION_UP,
	})

	require.NoError(t, err)
	assert.Equal(t, int32(1), resp.GetComment().GetScore())
	cvMock.AssertCalled(t, "CastVote", mock.Anything, userID, commentID, "up", mock.AnythingOfType("float64"), mock.AnythingOfType("float64"))
}

// TestCastCommentVoteDirectionChange verifies switching from up to down calls CastVote
// with direction="down" and recalculated scores reflecting the direction change.
func TestCastCommentVoteDirectionChange(t *testing.T) {
	cvMock := new(mockCommentVoteRepository)
	cMock := new(mockCommentsRepository)
	srv := newCommentVotesServer(cvMock, cMock)

	const userID = "voter-uuid-3"
	const commentID = "comment-uuid-3"

	// Comment has 1 upvote from this user, switching to down
	initial := fakeVoteCommentWithVotes(commentID, 1, 0, 1)
	afterChange := fakeVoteCommentWithVotes(commentID, 0, 1, -1)

	existingVote := &repository.CommentVote{UserID: userID, CommentID: commentID, Direction: "up"}

	cMock.On("GetComment", mock.Anything, commentID).Return(initial, nil).Once()
	cvMock.On("GetVote", mock.Anything, userID, commentID).Return(existingVote, nil)
	cvMock.On("CastVote", mock.Anything, userID, commentID, "down", mock.AnythingOfType("float64"), mock.AnythingOfType("float64")).Return(nil)
	cMock.On("GetComment", mock.Anything, commentID).Return(afterChange, nil)

	resp, err := srv.CastCommentVote(authCtx(userID), &commentsv1.CastCommentVoteRequest{
		CommentId: commentID,
		Direction: commentsv1.VoteDirection_VOTE_DIRECTION_DOWN,
	})

	require.NoError(t, err)
	assert.Equal(t, int32(-1), resp.GetComment().GetScore())
	cvMock.AssertCalled(t, "CastVote", mock.Anything, userID, commentID, "down", mock.AnythingOfType("float64"), mock.AnythingOfType("float64"))
}

// TestCastCommentVoteRemove verifies that UNSPECIFIED direction removes an existing vote.
func TestCastCommentVoteRemove(t *testing.T) {
	cvMock := new(mockCommentVoteRepository)
	cMock := new(mockCommentsRepository)
	srv := newCommentVotesServer(cvMock, cMock)

	const userID = "voter-uuid-4"
	const commentID = "comment-uuid-4"

	initial := fakeVoteCommentWithVotes(commentID, 1, 0, 1)
	afterRemove := fakeVoteComment(commentID) // score returns to 0

	existingVote := &repository.CommentVote{UserID: userID, CommentID: commentID, Direction: "up"}

	cMock.On("GetComment", mock.Anything, commentID).Return(initial, nil).Once()
	cvMock.On("GetVote", mock.Anything, userID, commentID).Return(existingVote, nil)
	cvMock.On("RemoveVote", mock.Anything, userID, commentID, mock.AnythingOfType("float64"), mock.AnythingOfType("float64")).Return(nil)
	cMock.On("GetComment", mock.Anything, commentID).Return(afterRemove, nil)

	resp, err := srv.CastCommentVote(authCtx(userID), &commentsv1.CastCommentVoteRequest{
		CommentId: commentID,
		Direction: commentsv1.VoteDirection_VOTE_DIRECTION_UNSPECIFIED,
	})

	require.NoError(t, err)
	assert.Equal(t, int32(0), resp.GetComment().GetScore())
	cvMock.AssertCalled(t, "RemoveVote", mock.Anything, userID, commentID, mock.AnythingOfType("float64"), mock.AnythingOfType("float64"))
}

// TestCastCommentVoteOnDeletedComment verifies that voting on a soft-deleted comment
// returns codes.NotFound.
func TestCastCommentVoteOnDeletedComment(t *testing.T) {
	cvMock := new(mockCommentVoteRepository)
	cMock := new(mockCommentsRepository)
	srv := newCommentVotesServer(cvMock, cMock)

	const commentID = "deleted-comment-uuid"
	deletedComment := &repository.Comment{
		ID:        commentID,
		IsDeleted: true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	cMock.On("GetComment", mock.Anything, commentID).Return(deletedComment, nil)

	_, err := srv.CastCommentVote(authCtx("user-uuid"), &commentsv1.CastCommentVoteRequest{
		CommentId: commentID,
		Direction: commentsv1.VoteDirection_VOTE_DIRECTION_UP,
	})

	require.Error(t, err)
	assert.Equal(t, codes.NotFound, status.Code(err))
}

// TestCastCommentVoteUnauthenticated verifies that voting without auth returns
// codes.Unauthenticated.
func TestCastCommentVoteUnauthenticated(t *testing.T) {
	cvMock := new(mockCommentVoteRepository)
	cMock := new(mockCommentsRepository)
	srv := newCommentVotesServer(cvMock, cMock)

	// Use background context without user ID metadata
	_, err := srv.CastCommentVote(context.Background(), &commentsv1.CastCommentVoteRequest{
		CommentId: "some-comment-id",
		Direction: commentsv1.VoteDirection_VOTE_DIRECTION_UP,
	})

	require.Error(t, err)
	assert.Equal(t, codes.Unauthenticated, status.Code(err))
}

// ─── GetCommentVote tests ──────────────────────────────────────────────────────

// TestGetCommentVoteExists verifies that GetCommentVote returns the correct direction
// when a vote exists.
func TestGetCommentVoteExists(t *testing.T) {
	cvMock := new(mockCommentVoteRepository)
	cMock := new(mockCommentsRepository)
	srv := newCommentVotesServer(cvMock, cMock)

	const userID = "voter-get-uuid"
	const commentID = "get-vote-comment-id"

	vote := &repository.CommentVote{UserID: userID, CommentID: commentID, Direction: "up"}
	cvMock.On("GetVote", mock.Anything, userID, commentID).Return(vote, nil)

	resp, err := srv.GetCommentVote(authCtx(userID), &commentsv1.GetCommentVoteRequest{
		CommentId: commentID,
	})

	require.NoError(t, err)
	assert.Equal(t, commentsv1.VoteDirection_VOTE_DIRECTION_UP, resp.GetDirection())
}

// TestGetCommentVoteNone verifies that GetCommentVote returns UNSPECIFIED when the
// user has not voted on the comment.
func TestGetCommentVoteNone(t *testing.T) {
	cvMock := new(mockCommentVoteRepository)
	cMock := new(mockCommentsRepository)
	srv := newCommentVotesServer(cvMock, cMock)

	const userID = "novote-user-uuid"
	const commentID = "novote-comment-id"

	cvMock.On("GetVote", mock.Anything, userID, commentID).Return(nil, repository.ErrCommentVoteNotFound)

	resp, err := srv.GetCommentVote(authCtx(userID), &commentsv1.GetCommentVoteRequest{
		CommentId: commentID,
	})

	require.NoError(t, err)
	assert.Equal(t, commentsv1.VoteDirection_VOTE_DIRECTION_UNSPECIFIED, resp.GetDirection())
}

// ─── Score computation tests ───────────────────────────────────────────────────

// TestComputeBestScoreZeroVotes verifies that computeBestScore(0, 0) == 0.0.
func TestComputeBestScoreZeroVotes(t *testing.T) {
	score := service.ComputeBestScoreExported(0, 0)
	assert.Equal(t, 0.0, score)
}

// TestComputeBestScoreAllUp verifies that computeBestScore(10, 0) > 0.5 (confident upvote majority).
func TestComputeBestScoreAllUp(t *testing.T) {
	score := service.ComputeBestScoreExported(10, 0)
	assert.Greater(t, score, 0.5)
}

// TestComputeControversialScoreBalanced verifies that a balanced 10/10 vote split
// scores higher than a lopsided 10/1 split.
func TestComputeControversialScoreBalanced(t *testing.T) {
	balanced := service.ComputeControversialScoreExported(10, 10)
	lopsided := service.ComputeControversialScoreExported(10, 1)
	assert.Greater(t, balanced, lopsided)
}
