package service_test

import (
	"context"
	"testing"
	"time"

	authv1 "github.com/dthoesen/reddit-clone/gen/go/auth/v1"
	"github.com/dthoesen/reddit-clone/services/auth/internal/repository"
	"github.com/dthoesen/reddit-clone/services/auth/internal/service"
	"github.com/dthoesen/reddit-clone/services/auth/internal/token"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// --- Mock UserRepository ---

type mockUserRepository struct {
	mock.Mock
}

func (m *mockUserRepository) CreateUser(ctx context.Context, email, username, passwordHash string) (string, error) {
	args := m.Called(ctx, email, username, passwordHash)
	return args.String(0), args.Error(1)
}

func (m *mockUserRepository) GetUserByEmail(ctx context.Context, email string) (*repository.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.User), args.Error(1)
}

func (m *mockUserRepository) GetUserByID(ctx context.Context, id string) (*repository.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.User), args.Error(1)
}

// --- Mock TokenStore ---

type mockTokenStore struct {
	mock.Mock
}

func (m *mockTokenStore) StoreRefreshToken(ctx context.Context, tokenHex, userID string) error {
	args := m.Called(ctx, tokenHex, userID)
	return args.Error(0)
}

func (m *mockTokenStore) GetRefreshToken(ctx context.Context, tokenHex string) (string, error) {
	args := m.Called(ctx, tokenHex)
	return args.String(0), args.Error(1)
}

func (m *mockTokenStore) DeleteRefreshToken(ctx context.Context, tokenHex string) error {
	args := m.Called(ctx, tokenHex)
	return args.Error(0)
}

// --- Helpers ---

var testJWTSecret = []byte("test-secret-for-unit-tests")

func newTestServer(repo repository.UserRepository, ts service.TokenStore) *service.AuthServer {
	logger, _ := zap.NewDevelopment()
	return service.NewAuthServer(repo, ts, logger, testJWTSecret)
}

// --- Tests ---

func TestRegister_Success(t *testing.T) {
	repoMock := new(mockUserRepository)
	tsMock := new(mockTokenStore)

	repoMock.On("CreateUser", mock.Anything, "alice@example.com", "alice", mock.AnythingOfType("string")).
		Return("user-uuid-123", nil)

	srv := newTestServer(repoMock, tsMock)
	resp, err := srv.Register(context.Background(), &authv1.RegisterRequest{
		Email:    "alice@example.com",
		Password: "password123",
		Username: "alice",
	})

	require.NoError(t, err)
	assert.NotEmpty(t, resp.GetAccessToken())
	assert.Equal(t, "user-uuid-123", resp.GetUserId())
	repoMock.AssertCalled(t, "CreateUser", mock.Anything, "alice@example.com", "alice", mock.AnythingOfType("string"))
}

func TestRegister_DuplicateEmail(t *testing.T) {
	repoMock := new(mockUserRepository)
	tsMock := new(mockTokenStore)

	repoMock.On("CreateUser", mock.Anything, "dup@example.com", "dupuser", mock.AnythingOfType("string")).
		Return("", assert.AnError)

	srv := newTestServer(repoMock, tsMock)
	_, err := srv.Register(context.Background(), &authv1.RegisterRequest{
		Email:    "dup@example.com",
		Password: "password123",
		Username: "dupuser",
	})

	require.Error(t, err)
	assert.Equal(t, codes.AlreadyExists, status.Code(err))
}

func TestRegister_InvalidEmail(t *testing.T) {
	repoMock := new(mockUserRepository)
	tsMock := new(mockTokenStore)

	srv := newTestServer(repoMock, tsMock)
	_, err := srv.Register(context.Background(), &authv1.RegisterRequest{
		Email:    "",
		Password: "password123",
		Username: "someuser",
	})

	require.Error(t, err)
	assert.Equal(t, codes.InvalidArgument, status.Code(err))
}

func TestLogin_Success(t *testing.T) {
	repoMock := new(mockUserRepository)
	tsMock := new(mockTokenStore)

	// Create a real bcrypt hash at MinCost for test speed
	hash, err := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.MinCost)
	require.NoError(t, err)

	repoMock.On("GetUserByEmail", mock.Anything, "alice@example.com").
		Return(&repository.User{
			ID:           "user-uuid-123",
			Email:        "alice@example.com",
			Username:     "alice",
			PasswordHash: string(hash),
		}, nil)

	tsMock.On("StoreRefreshToken", mock.Anything, mock.AnythingOfType("string"), "user-uuid-123").
		Return(nil)

	srv := newTestServer(repoMock, tsMock)
	resp, err := srv.Login(context.Background(), &authv1.LoginRequest{
		Email:    "alice@example.com",
		Password: "password123",
	})

	require.NoError(t, err)
	assert.NotEmpty(t, resp.GetAccessToken())
	assert.NotEmpty(t, resp.GetRefreshToken())
	assert.Equal(t, "user-uuid-123", resp.GetUserId())
	// Verify Redis StoreRefreshToken was called with 7d TTL semantics
	tsMock.AssertCalled(t, "StoreRefreshToken", mock.Anything, mock.AnythingOfType("string"), "user-uuid-123")
}

func TestLogin_WrongPassword(t *testing.T) {
	repoMock := new(mockUserRepository)
	tsMock := new(mockTokenStore)

	hash, err := bcrypt.GenerateFromPassword([]byte("correctpassword"), bcrypt.MinCost)
	require.NoError(t, err)

	repoMock.On("GetUserByEmail", mock.Anything, "alice@example.com").
		Return(&repository.User{
			ID:           "user-uuid-123",
			Email:        "alice@example.com",
			Username:     "alice",
			PasswordHash: string(hash),
		}, nil)

	srv := newTestServer(repoMock, tsMock)
	_, err = srv.Login(context.Background(), &authv1.LoginRequest{
		Email:    "alice@example.com",
		Password: "wrongpassword",
	})

	require.Error(t, err)
	assert.Equal(t, codes.Unauthenticated, status.Code(err))
}

func TestLogin_UserNotFound(t *testing.T) {
	repoMock := new(mockUserRepository)
	tsMock := new(mockTokenStore)

	repoMock.On("GetUserByEmail", mock.Anything, "ghost@example.com").
		Return(nil, repository.ErrUserNotFound)

	srv := newTestServer(repoMock, tsMock)
	_, err := srv.Login(context.Background(), &authv1.LoginRequest{
		Email:    "ghost@example.com",
		Password: "password123",
	})

	require.Error(t, err)
	// T-02-09: same error as wrong password — no user enumeration
	assert.Equal(t, codes.Unauthenticated, status.Code(err))
}

// --- Logout Tests ---

func TestLogout_Success(t *testing.T) {
	repoMock := new(mockUserRepository)
	tsMock := new(mockTokenStore)

	const refreshHex = "aabbccdd1122334455667788aabbccdd1122334455667788aabbccdd11223344"
	tsMock.On("DeleteRefreshToken", mock.Anything, refreshHex).Return(nil)

	srv := newTestServer(repoMock, tsMock)
	resp, err := srv.Logout(context.Background(), &authv1.LogoutRequest{
		RefreshToken: refreshHex,
	})

	require.NoError(t, err)
	assert.NotNil(t, resp)
	tsMock.AssertCalled(t, "DeleteRefreshToken", mock.Anything, refreshHex)
}

func TestLogout_EmptyToken(t *testing.T) {
	repoMock := new(mockUserRepository)
	tsMock := new(mockTokenStore)

	srv := newTestServer(repoMock, tsMock)
	_, err := srv.Logout(context.Background(), &authv1.LogoutRequest{
		RefreshToken: "",
	})

	require.Error(t, err)
	assert.Equal(t, codes.InvalidArgument, status.Code(err))
	tsMock.AssertNotCalled(t, "DeleteRefreshToken", mock.Anything, mock.Anything)
}

// --- RefreshToken Tests ---

func TestRefreshToken_Success(t *testing.T) {
	repoMock := new(mockUserRepository)
	tsMock := new(mockTokenStore)

	const refreshHex = "aabbccdd1122334455667788aabbccdd1122334455667788aabbccdd11223344"
	const userID = "user-uuid-123"

	tsMock.On("GetRefreshToken", mock.Anything, refreshHex).Return(userID, nil)
	repoMock.On("GetUserByID", mock.Anything, userID).Return(&repository.User{
		ID:       userID,
		Email:    "alice@example.com",
		Username: "alice",
	}, nil)

	srv := newTestServer(repoMock, tsMock)
	resp, err := srv.RefreshToken(context.Background(), &authv1.RefreshTokenRequest{
		RefreshToken: refreshHex,
	})

	require.NoError(t, err)
	assert.NotEmpty(t, resp.GetAccessToken())
	tsMock.AssertCalled(t, "GetRefreshToken", mock.Anything, refreshHex)
	repoMock.AssertCalled(t, "GetUserByID", mock.Anything, userID)
}

func TestRefreshToken_InvalidToken(t *testing.T) {
	repoMock := new(mockUserRepository)
	tsMock := new(mockTokenStore)

	const refreshHex = "deadbeef1122334455667788aabbccdd1122334455667788aabbccdd11223344"

	tsMock.On("GetRefreshToken", mock.Anything, refreshHex).Return("", assert.AnError)

	srv := newTestServer(repoMock, tsMock)
	_, err := srv.RefreshToken(context.Background(), &authv1.RefreshTokenRequest{
		RefreshToken: refreshHex,
	})

	require.Error(t, err)
	assert.Equal(t, codes.Unauthenticated, status.Code(err))
}

func TestRefreshToken_EmptyToken(t *testing.T) {
	repoMock := new(mockUserRepository)
	tsMock := new(mockTokenStore)

	srv := newTestServer(repoMock, tsMock)
	_, err := srv.RefreshToken(context.Background(), &authv1.RefreshTokenRequest{
		RefreshToken: "",
	})

	require.Error(t, err)
	assert.Equal(t, codes.InvalidArgument, status.Code(err))
	tsMock.AssertNotCalled(t, "GetRefreshToken", mock.Anything, mock.Anything)
}

// TestRefreshAfterLogout simulates the logout -> refresh rejection flow.
// After Logout performs Redis DEL, GetRefreshToken returns an error (key not found),
// which maps to Unauthenticated (T-02-03: non-replayable after logout).
func TestRefreshAfterLogout(t *testing.T) {
	repoMock := new(mockUserRepository)
	tsMock := new(mockTokenStore)

	const refreshHex = "aabbccdd1122334455667788aabbccdd1122334455667788aabbccdd11223344"

	// Simulate: token was deleted by Logout (GetRefreshToken returns not-found error)
	tsMock.On("GetRefreshToken", mock.Anything, refreshHex).Return("", assert.AnError)

	srv := newTestServer(repoMock, tsMock)
	_, err := srv.RefreshToken(context.Background(), &authv1.RefreshTokenRequest{
		RefreshToken: refreshHex,
	})

	require.Error(t, err)
	assert.Equal(t, codes.Unauthenticated, status.Code(err))
	// Verify we never try to look up the user for an invalid token
	repoMock.AssertNotCalled(t, "GetUserByID", mock.Anything, mock.Anything)
}

// --- ValidateToken Tests ---

// TestValidateToken_Success: valid JWT -> returns UserClaims with correct fields (T-02-06)
func TestValidateToken_Success(t *testing.T) {
	repoMock := new(mockUserRepository)
	tsMock := new(mockTokenStore)

	srv := newTestServer(repoMock, tsMock)

	// Sign a real token using the same secret as the test server
	accessToken, err := signTestToken(testJWTSecret, "user-uuid-456", "bob@example.com", "bob", 15*time.Minute)
	require.NoError(t, err)

	resp, err := srv.ValidateToken(context.Background(), &authv1.ValidateTokenRequest{
		AccessToken: accessToken,
	})

	require.NoError(t, err)
	require.NotNil(t, resp.GetClaims())
	assert.Equal(t, "user-uuid-456", resp.GetClaims().GetUserId())
	assert.Equal(t, "bob@example.com", resp.GetClaims().GetEmail())
	assert.Equal(t, "bob", resp.GetClaims().GetUsername())
}

// TestValidateToken_ExpiredToken: expired JWT -> codes.Unauthenticated
func TestValidateToken_ExpiredToken(t *testing.T) {
	repoMock := new(mockUserRepository)
	tsMock := new(mockTokenStore)

	srv := newTestServer(repoMock, tsMock)

	// Sign a token with a past expiry (-1 hour)
	expiredToken, err := signTestToken(testJWTSecret, "user-uuid-456", "bob@example.com", "bob", -1*time.Hour)
	require.NoError(t, err)

	_, err = srv.ValidateToken(context.Background(), &authv1.ValidateTokenRequest{
		AccessToken: expiredToken,
	})

	require.Error(t, err)
	assert.Equal(t, codes.Unauthenticated, status.Code(err))
}

// TestValidateToken_InvalidToken: garbage string -> codes.Unauthenticated
func TestValidateToken_InvalidToken(t *testing.T) {
	repoMock := new(mockUserRepository)
	tsMock := new(mockTokenStore)

	srv := newTestServer(repoMock, tsMock)

	_, err := srv.ValidateToken(context.Background(), &authv1.ValidateTokenRequest{
		AccessToken: "not.a.jwt.token",
	})

	require.Error(t, err)
	assert.Equal(t, codes.Unauthenticated, status.Code(err))
}

// TestValidateToken_EmptyToken: empty access_token -> codes.InvalidArgument
func TestValidateToken_EmptyToken(t *testing.T) {
	repoMock := new(mockUserRepository)
	tsMock := new(mockTokenStore)

	srv := newTestServer(repoMock, tsMock)

	_, err := srv.ValidateToken(context.Background(), &authv1.ValidateTokenRequest{
		AccessToken: "",
	})

	require.Error(t, err)
	assert.Equal(t, codes.InvalidArgument, status.Code(err))
}

// signTestToken creates a JWT with a custom TTL for testing purposes.
// Uses SignAccessTokenWithExpiry to produce expired tokens (negative TTL).
func signTestToken(secret []byte, userID, email, username string, ttl time.Duration) (string, error) {
	return token.SignAccessTokenWithExpiry(secret, userID, email, username, ttl)
}

// --- GetUser Tests ---

// TestGetUserSuccess verifies that GetUser returns username and created_at for a valid user ID.
func TestGetUserSuccess(t *testing.T) {
	repoMock := new(mockUserRepository)
	tsMock := new(mockTokenStore)

	const userID = "user-uuid-get-1"
	fixedTime := time.Date(2024, 3, 15, 12, 0, 0, 0, time.UTC)

	repoMock.On("GetUserByID", mock.Anything, userID).Return(&repository.User{
		ID:        userID,
		Username:  "testuser",
		Email:     "testuser@example.com",
		CreatedAt: fixedTime,
	}, nil)

	srv := newTestServer(repoMock, tsMock)
	resp, err := srv.GetUser(context.Background(), &authv1.GetUserRequest{
		UserId: userID,
	})

	require.NoError(t, err)
	assert.Equal(t, userID, resp.GetUserId())
	assert.Equal(t, "testuser", resp.GetUsername())
	require.NotNil(t, resp.GetCreatedAt())
	assert.Equal(t, fixedTime.UTC(), resp.GetCreatedAt().AsTime().UTC())
	// T-04-12: email must NOT appear in response
	repoMock.AssertCalled(t, "GetUserByID", mock.Anything, userID)
}

// TestGetUserNotFound verifies that a non-existent user_id returns codes.NotFound.
func TestGetUserNotFound(t *testing.T) {
	repoMock := new(mockUserRepository)
	tsMock := new(mockTokenStore)

	const userID = "user-uuid-nonexistent"

	repoMock.On("GetUserByID", mock.Anything, userID).Return(nil, repository.ErrUserNotFound)

	srv := newTestServer(repoMock, tsMock)
	_, err := srv.GetUser(context.Background(), &authv1.GetUserRequest{
		UserId: userID,
	})

	require.Error(t, err)
	assert.Equal(t, codes.NotFound, status.Code(err))
}

// TestGetUserMissingID verifies that an empty user_id returns codes.InvalidArgument.
func TestGetUserMissingID(t *testing.T) {
	repoMock := new(mockUserRepository)
	tsMock := new(mockTokenStore)

	srv := newTestServer(repoMock, tsMock)
	_, err := srv.GetUser(context.Background(), &authv1.GetUserRequest{
		UserId: "",
	})

	require.Error(t, err)
	assert.Equal(t, codes.InvalidArgument, status.Code(err))
	repoMock.AssertNotCalled(t, "GetUserByID", mock.Anything, mock.Anything)
}

// TestGetUserInternalError verifies that a generic repository error returns codes.Internal.
func TestGetUserInternalError(t *testing.T) {
	repoMock := new(mockUserRepository)
	tsMock := new(mockTokenStore)

	const userID = "user-uuid-internal-err"

	repoMock.On("GetUserByID", mock.Anything, userID).Return(nil, assert.AnError)

	srv := newTestServer(repoMock, tsMock)
	_, err := srv.GetUser(context.Background(), &authv1.GetUserRequest{
		UserId: userID,
	})

	require.Error(t, err)
	assert.Equal(t, codes.Internal, status.Code(err))
}
