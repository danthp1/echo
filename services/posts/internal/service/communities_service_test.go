package service_test

import (
	"context"
	"testing"
	"time"

	communitiesv1 "github.com/dthoesen/reddit-clone/gen/go/communities/v1"
	"github.com/dthoesen/reddit-clone/services/posts/internal/events"
	"github.com/dthoesen/reddit-clone/services/posts/internal/repository"
	"github.com/dthoesen/reddit-clone/services/posts/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// ─── Mock CommunityRepository ───────────────────────────────────────────────

type mockCommunityRepository struct {
	mock.Mock
}

func (m *mockCommunityRepository) CreateCommunity(ctx context.Context, name, slug, description, creatorID string) (*repository.Community, error) {
	args := m.Called(ctx, name, slug, description, creatorID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.Community), args.Error(1)
}

func (m *mockCommunityRepository) GetCommunity(ctx context.Context, slug string) (*repository.Community, error) {
	args := m.Called(ctx, slug)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.Community), args.Error(1)
}

func (m *mockCommunityRepository) GetCommunityByID(ctx context.Context, id string) (*repository.Community, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.Community), args.Error(1)
}

func (m *mockCommunityRepository) JoinCommunity(ctx context.Context, communityID, userID string) error {
	args := m.Called(ctx, communityID, userID)
	return args.Error(0)
}

func (m *mockCommunityRepository) LeaveCommunity(ctx context.Context, communityID, userID string) error {
	args := m.Called(ctx, communityID, userID)
	return args.Error(0)
}

func (m *mockCommunityRepository) IsMember(ctx context.Context, communityID, userID string) (bool, error) {
	args := m.Called(ctx, communityID, userID)
	return args.Bool(0), args.Error(1)
}

func (m *mockCommunityRepository) IsModerator(ctx context.Context, communityID, userID string) (bool, error) {
	args := m.Called(ctx, communityID, userID)
	return args.Bool(0), args.Error(1)
}

func (m *mockCommunityRepository) IsBanned(ctx context.Context, communityID, userID string) (bool, error) {
	args := m.Called(ctx, communityID, userID)
	return args.Bool(0), args.Error(1)
}

func (m *mockCommunityRepository) BanUser(ctx context.Context, communityID, userID, bannedBy, reason string) error {
	args := m.Called(ctx, communityID, userID, bannedBy, reason)
	return args.Error(0)
}

func (m *mockCommunityRepository) UnbanUser(ctx context.Context, communityID, userID string) error {
	args := m.Called(ctx, communityID, userID)
	return args.Error(0)
}

func (m *mockCommunityRepository) UpdateCommunity(ctx context.Context, communityID, description string) (*repository.Community, error) {
	args := m.Called(ctx, communityID, description)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.Community), args.Error(1)
}

// ─── No-op EventProducer ─────────────────────────────────────────────────────

// newNoopProducer creates an EventProducer that does not connect to Kafka.
// It uses a nil writer — Produce calls are accepted but no messages are actually sent.
// In unit tests we don't verify Kafka connectivity; we only verify service logic.
func newNoopProducer() *events.EventProducer {
	return events.NewEventProducer([]string{"localhost:9999"}, zap.NewNop())
}

// ─── Test helpers ─────────────────────────────────────────────────────────────

func authCtx(userID string) context.Context {
	return metadata.NewIncomingContext(context.Background(), metadata.Pairs("x-user-id", userID))
}

func fakeCommunity(id, name, slug string) *repository.Community {
	return &repository.Community{
		ID:          id,
		Name:        name,
		Slug:        slug,
		Description: "test community",
		CreatorID:   "creator-uuid",
		MemberCount: 1,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
}

func newCommunitiesServer(repo repository.CommunityRepository) *service.CommunitiesServer {
	return service.NewCommunitiesServer(repo, newNoopProducer(), zap.NewNop())
}

// ─── Tests ───────────────────────────────────────────────────────────────────

// TestCreateCommunitySuccess verifies that a valid authenticated request creates a community.
func TestCreateCommunitySuccess(t *testing.T) {
	repoMock := new(mockCommunityRepository)
	srv := newCommunitiesServer(repoMock)

	community := fakeCommunity("comm-uuid-1", "golang", "golang")
	// Mock accepts any slug derived from "golang"
	repoMock.On("CreateCommunity", mock.Anything, "golang", mock.AnythingOfType("string"), "Go programming", "user-uuid").
		Return(community, nil)

	resp, err := srv.CreateCommunity(authCtx("user-uuid"), &communitiesv1.CreateCommunityRequest{
		Name:        "golang",
		Description: "Go programming",
	})

	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, "golang", resp.GetCommunity().GetName())
}

// TestCreateCommunityMissingAuth verifies that requests without x-user-id return Unauthenticated.
func TestCreateCommunityMissingAuth(t *testing.T) {
	repoMock := new(mockCommunityRepository)
	srv := newCommunitiesServer(repoMock)

	_, err := srv.CreateCommunity(context.Background(), &communitiesv1.CreateCommunityRequest{
		Name: "golang",
	})

	require.Error(t, err)
	assert.Equal(t, codes.Unauthenticated, status.Code(err))
}

// TestCreateCommunityDuplicate verifies that a duplicate name error maps to codes.AlreadyExists.
func TestCreateCommunityDuplicate(t *testing.T) {
	// Use a mock that always returns a duplicate key error
	repoMock := new(mockCommunityRepository)
	repoMock.On("CreateCommunity", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(nil, newDuplicateError())
	srv := newCommunitiesServer(repoMock)

	_, err := srv.CreateCommunity(authCtx("user-uuid"), &communitiesv1.CreateCommunityRequest{
		Name:        "golang",
		Description: "desc",
	})

	require.Error(t, err)
	assert.Equal(t, codes.AlreadyExists, status.Code(err))
}

// duplicateError is a simple error that contains "duplicate" for testing.
type duplicateError struct{}

func (e *duplicateError) Error() string { return "ERROR: duplicate key value violates unique constraint" }

func newDuplicateError() error { return &duplicateError{} }

// TestCreateCommunityValidation verifies that a name shorter than 3 chars returns InvalidArgument.
func TestCreateCommunityValidation(t *testing.T) {
	repoMock := new(mockCommunityRepository)
	srv := newCommunitiesServer(repoMock)

	_, err := srv.CreateCommunity(authCtx("user-uuid"), &communitiesv1.CreateCommunityRequest{
		Name: "ab", // 2 chars — below min=3
	})

	require.Error(t, err)
	assert.Equal(t, codes.InvalidArgument, status.Code(err))
}

// TestGetCommunitySuccess verifies that GetCommunity returns the community for a valid slug.
func TestGetCommunitySuccess(t *testing.T) {
	repoMock := new(mockCommunityRepository)
	srv := newCommunitiesServer(repoMock)

	community := fakeCommunity("comm-uuid-2", "rust", "rust")
	repoMock.On("GetCommunity", mock.Anything, "rust").Return(community, nil)

	resp, err := srv.GetCommunity(context.Background(), &communitiesv1.GetCommunityRequest{
		Slug: "rust",
	})

	require.NoError(t, err)
	assert.Equal(t, "rust", resp.GetCommunity().GetName())
}

// TestGetCommunityNotFound verifies that ErrCommunityNotFound maps to codes.NotFound.
func TestGetCommunityNotFound(t *testing.T) {
	repoMock := new(mockCommunityRepository)
	srv := newCommunitiesServer(repoMock)

	repoMock.On("GetCommunity", mock.Anything, "nonexistent").
		Return(nil, repository.ErrCommunityNotFound)

	_, err := srv.GetCommunity(context.Background(), &communitiesv1.GetCommunityRequest{
		Slug: "nonexistent",
	})

	require.Error(t, err)
	assert.Equal(t, codes.NotFound, status.Code(err))
}

// TestJoinCommunitySuccess verifies that JoinCommunity with valid auth succeeds.
func TestJoinCommunitySuccess(t *testing.T) {
	repoMock := new(mockCommunityRepository)
	srv := newCommunitiesServer(repoMock)

	repoMock.On("JoinCommunity", mock.Anything, "comm-id", "user-uuid").Return(nil)

	resp, err := srv.JoinCommunity(authCtx("user-uuid"), &communitiesv1.JoinCommunityRequest{
		CommunityId: "comm-id",
	})

	require.NoError(t, err)
	assert.NotNil(t, resp)
}

// TestJoinCommunityAlreadyMember verifies that ErrAlreadyMember maps to codes.AlreadyExists.
func TestJoinCommunityAlreadyMember(t *testing.T) {
	repoMock := new(mockCommunityRepository)
	srv := newCommunitiesServer(repoMock)

	repoMock.On("JoinCommunity", mock.Anything, "comm-id", "user-uuid").
		Return(repository.ErrAlreadyMember)

	_, err := srv.JoinCommunity(authCtx("user-uuid"), &communitiesv1.JoinCommunityRequest{
		CommunityId: "comm-id",
	})

	require.Error(t, err)
	assert.Equal(t, codes.AlreadyExists, status.Code(err))
}

// TestLeaveCommunityNotMember verifies that ErrNotMember maps to codes.NotFound.
func TestLeaveCommunityNotMember(t *testing.T) {
	repoMock := new(mockCommunityRepository)
	srv := newCommunitiesServer(repoMock)

	repoMock.On("LeaveCommunity", mock.Anything, "comm-id", "user-uuid").
		Return(repository.ErrNotMember)

	_, err := srv.LeaveCommunity(authCtx("user-uuid"), &communitiesv1.LeaveCommunityRequest{
		CommunityId: "comm-id",
	})

	require.Error(t, err)
	assert.Equal(t, codes.NotFound, status.Code(err))
}
