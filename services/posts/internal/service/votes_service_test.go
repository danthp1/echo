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

// ─── Mock VoteRepository ─────────────────────────────────────────────────────

type mockVoteRepository struct {
	mock.Mock
}

func (m *mockVoteRepository) CastVote(ctx context.Context, userID, postID, direction string, hotScore float64) error {
	args := m.Called(ctx, userID, postID, direction, hotScore)
	return args.Error(0)
}

func (m *mockVoteRepository) GetVote(ctx context.Context, userID, postID string) (*repository.Vote, error) {
	args := m.Called(ctx, userID, postID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.Vote), args.Error(1)
}

func (m *mockVoteRepository) RemoveVote(ctx context.Context, userID, postID string, hotScore float64) error {
	args := m.Called(ctx, userID, postID, hotScore)
	return args.Error(0)
}

// ─── Test helpers ─────────────────────────────────────────────────────────────

func newVotesServer(voteRepo repository.VoteRepository, postRepo repository.PostRepository) *service.VotesServer {
	return service.NewVotesServer(voteRepo, postRepo, newNoopProducer(), zap.NewNop())
}

func fakeVotePost(id string) *repository.Post {
	return &repository.Post{
		ID:          id,
		CommunityID: "comm-uuid",
		AuthorID:    "author-uuid",
		Title:       "Vote Test Post",
		PostType:    "text",
		IsDeleted:   false,
		Upvotes:     0,
		Downvotes:   0,
		Score:       0,
		HotScore:    0,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
}

func updatedVotePost(id string, upvotes, downvotes, score int) *repository.Post {
	return &repository.Post{
		ID:          id,
		CommunityID: "comm-uuid",
		AuthorID:    "author-uuid",
		Title:       "Vote Test Post",
		PostType:    "text",
		IsDeleted:   false,
		Upvotes:     upvotes,
		Downvotes:   downvotes,
		Score:       score,
		HotScore:    1.0,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
}

// ─── CastVote tests ───────────────────────────────────────────────────────────

// TestCastVoteUpSuccess verifies VOTE-01: casting an UP vote succeeds with updated post.
func TestCastVoteUpSuccess(t *testing.T) {
	voteMock := new(mockVoteRepository)
	postMock := new(mockPostRepository)
	srv := newVotesServer(voteMock, postMock)

	const userID = "voter-uuid-1"
	const postID = "vote-post-uuid-1"

	initial := fakeVotePost(postID)
	upvoted := updatedVotePost(postID, 1, 0, 1)

	// GetPost for vote validation
	postMock.On("GetPost", mock.Anything, postID).Return(initial, nil).Once()
	// GetVote returns no existing vote (new vote)
	voteMock.On("GetVote", mock.Anything, userID, postID).Return(nil, repository.ErrVoteNotFound)
	// CastVote succeeds
	voteMock.On("CastVote", mock.Anything, userID, postID, "up", mock.AnythingOfType("float64")).Return(nil)
	// GetPost after vote for response
	postMock.On("GetPost", mock.Anything, postID).Return(upvoted, nil)

	resp, err := srv.CastVote(authCtx(userID), &postsv1.CastVoteRequest{
		PostId:    postID,
		Direction: postsv1.VoteDirection_VOTE_DIRECTION_UP,
	})

	require.NoError(t, err)
	assert.Equal(t, int32(1), resp.GetPost().GetScore())
	assert.Equal(t, int32(1), resp.GetPost().GetUpvotes())
}

// TestCastVoteDownSuccess verifies that a DOWN vote is applied correctly.
func TestCastVoteDownSuccess(t *testing.T) {
	voteMock := new(mockVoteRepository)
	postMock := new(mockPostRepository)
	srv := newVotesServer(voteMock, postMock)

	const userID = "voter-uuid-2"
	const postID = "vote-post-uuid-2"

	initial := fakeVotePost(postID)
	downvoted := updatedVotePost(postID, 0, 1, -1)

	postMock.On("GetPost", mock.Anything, postID).Return(initial, nil).Once()
	voteMock.On("GetVote", mock.Anything, userID, postID).Return(nil, repository.ErrVoteNotFound)
	voteMock.On("CastVote", mock.Anything, userID, postID, "down", mock.AnythingOfType("float64")).Return(nil)
	postMock.On("GetPost", mock.Anything, postID).Return(downvoted, nil)

	resp, err := srv.CastVote(authCtx(userID), &postsv1.CastVoteRequest{
		PostId:    postID,
		Direction: postsv1.VoteDirection_VOTE_DIRECTION_DOWN,
	})

	require.NoError(t, err)
	assert.Equal(t, int32(-1), resp.GetPost().GetScore())
	assert.Equal(t, int32(1), resp.GetPost().GetDownvotes())
}

// TestCastVoteRemove verifies that NONE direction removes an existing vote.
func TestCastVoteRemove(t *testing.T) {
	voteMock := new(mockVoteRepository)
	postMock := new(mockPostRepository)
	srv := newVotesServer(voteMock, postMock)

	const userID = "voter-uuid-3"
	const postID = "vote-post-uuid-3"

	// Post has 1 upvote from this user
	initial := updatedVotePost(postID, 1, 0, 1)
	afterRemove := fakeVotePost(postID) // score returns to 0

	existingVote := &repository.Vote{UserID: userID, PostID: postID, Direction: "up"}

	postMock.On("GetPost", mock.Anything, postID).Return(initial, nil).Once()
	voteMock.On("GetVote", mock.Anything, userID, postID).Return(existingVote, nil)
	voteMock.On("RemoveVote", mock.Anything, userID, postID, mock.AnythingOfType("float64")).Return(nil)
	postMock.On("GetPost", mock.Anything, postID).Return(afterRemove, nil)

	resp, err := srv.CastVote(authCtx(userID), &postsv1.CastVoteRequest{
		PostId:    postID,
		Direction: postsv1.VoteDirection_VOTE_DIRECTION_UNSPECIFIED, // NONE = remove
	})

	require.NoError(t, err)
	assert.Equal(t, int32(0), resp.GetPost().GetScore())
	voteMock.AssertCalled(t, "RemoveVote", mock.Anything, userID, postID, mock.AnythingOfType("float64"))
}

// TestCastVotePostNotFound verifies that voting on a non-existent post returns codes.NotFound.
func TestCastVotePostNotFound(t *testing.T) {
	voteMock := new(mockVoteRepository)
	postMock := new(mockPostRepository)
	srv := newVotesServer(voteMock, postMock)

	postMock.On("GetPost", mock.Anything, "ghost-post-id").Return(nil, repository.ErrPostNotFound)

	_, err := srv.CastVote(authCtx("user-uuid"), &postsv1.CastVoteRequest{
		PostId:    "ghost-post-id",
		Direction: postsv1.VoteDirection_VOTE_DIRECTION_UP,
	})

	require.Error(t, err)
	assert.Equal(t, codes.NotFound, status.Code(err))
}

// TestCastVoteDeletedPost verifies that voting on a deleted post returns codes.NotFound.
func TestCastVoteDeletedPost(t *testing.T) {
	voteMock := new(mockVoteRepository)
	postMock := new(mockPostRepository)
	srv := newVotesServer(voteMock, postMock)

	const postID = "deleted-vote-post"
	deletedPost := &repository.Post{
		ID:        postID,
		IsDeleted: true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	postMock.On("GetPost", mock.Anything, postID).Return(deletedPost, nil)

	_, err := srv.CastVote(authCtx("user-uuid"), &postsv1.CastVoteRequest{
		PostId:    postID,
		Direction: postsv1.VoteDirection_VOTE_DIRECTION_UP,
	})

	require.Error(t, err)
	assert.Equal(t, codes.NotFound, status.Code(err))
}

// TestCastVoteMissingAuth verifies that voting without auth returns codes.Unauthenticated.
func TestCastVoteMissingAuth(t *testing.T) {
	voteMock := new(mockVoteRepository)
	postMock := new(mockPostRepository)
	srv := newVotesServer(voteMock, postMock)

	_, err := srv.CastVote(context.Background(), &postsv1.CastVoteRequest{
		PostId:    "some-post-id",
		Direction: postsv1.VoteDirection_VOTE_DIRECTION_UP,
	})

	require.Error(t, err)
	assert.Equal(t, codes.Unauthenticated, status.Code(err))
}

// ─── GetVote tests ─────────────────────────────────────────────────────────────

// TestGetVoteExists verifies that GetVote returns the correct direction for a voted post.
func TestGetVoteExists(t *testing.T) {
	voteMock := new(mockVoteRepository)
	postMock := new(mockPostRepository)
	srv := newVotesServer(voteMock, postMock)

	const userID = "voter-get-uuid"
	const postID = "get-vote-post-id"

	vote := &repository.Vote{UserID: userID, PostID: postID, Direction: "up"}
	voteMock.On("GetVote", mock.Anything, userID, postID).Return(vote, nil)

	resp, err := srv.GetVote(authCtx(userID), &postsv1.GetVoteRequest{
		PostId: postID,
	})

	require.NoError(t, err)
	assert.Equal(t, postsv1.VoteDirection_VOTE_DIRECTION_UP, resp.GetDirection())
}

// TestGetVoteNone verifies that GetVote returns UNSPECIFIED when user has not voted.
func TestGetVoteNone(t *testing.T) {
	voteMock := new(mockVoteRepository)
	postMock := new(mockPostRepository)
	srv := newVotesServer(voteMock, postMock)

	const userID = "novote-user-uuid"
	const postID = "novote-post-id"

	voteMock.On("GetVote", mock.Anything, userID, postID).Return(nil, repository.ErrVoteNotFound)

	resp, err := srv.GetVote(authCtx(userID), &postsv1.GetVoteRequest{
		PostId: postID,
	})

	require.NoError(t, err)
	assert.Equal(t, postsv1.VoteDirection_VOTE_DIRECTION_UNSPECIFIED, resp.GetDirection())
}
