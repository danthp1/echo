package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	authv1 "github.com/dthoesen/reddit-clone/gen/go/auth/v1"
	"github.com/dthoesen/reddit-clone/services/auth/internal/repository"
	"github.com/dthoesen/reddit-clone/services/auth/internal/token"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	bcryptCost          = 12 // T-02-01: cost >= 10; 12 is ~400ms on modern hardware
	refreshTokenTTL     = 7 * 24 * time.Hour
	refreshTokenKeyPfx  = "refresh:token:" // Redis key prefix for opaque refresh tokens
)

// TokenStore abstracts Redis operations for refresh token management.
// Using an interface here (instead of *redis.Client directly) enables unit
// testing without a live Redis server.
type TokenStore interface {
	// StoreRefreshToken saves tokenHex → userID with the 7-day TTL.
	StoreRefreshToken(ctx context.Context, tokenHex, userID string) error
	// GetRefreshToken retrieves the userID associated with tokenHex.
	GetRefreshToken(ctx context.Context, tokenHex string) (string, error)
	// DeleteRefreshToken removes the tokenHex key (used on Logout).
	DeleteRefreshToken(ctx context.Context, tokenHex string) error
}

// AuthServer implements the gRPC AuthServiceServer interface.
// All 5 RPCs are fully implemented: Register, Login, Logout, RefreshToken, ValidateToken.
type AuthServer struct {
	authv1.UnimplementedAuthServiceServer
	repo      repository.UserRepository
	tokens    TokenStore
	logger    *zap.Logger
	jwtSecret []byte
	validate  *validator.Validate
}

// NewAuthServer constructs an AuthServer with all dependencies injected.
func NewAuthServer(
	repo repository.UserRepository,
	tokens TokenStore,
	logger *zap.Logger,
	jwtSecret []byte,
) *AuthServer {
	return &AuthServer{
		repo:      repo,
		tokens:    tokens,
		logger:    logger,
		jwtSecret: jwtSecret,
		validate:  validator.New(),
	}
}

// registerInput holds the validated fields for a Register request.
type registerInput struct {
	Email    string `validate:"required,email"`
	Password string `validate:"required,min=8,max=72"`
	Username string `validate:"required,min=3,max=20,alphanum"`
}

// loginInput holds the validated fields for a Login request.
type loginInput struct {
	Email    string `validate:"required,email"`
	Password string `validate:"required"`
}

// Register creates a new user account. It validates input, hashes the password
// with bcrypt (cost 12), persists the user, and returns a JWT access token.
func (s *AuthServer) Register(ctx context.Context, req *authv1.RegisterRequest) (*authv1.RegisterResponse, error) {
	inp := registerInput{
		Email:    req.GetEmail(),
		Password: req.GetPassword(),
		Username: req.GetUsername(),
	}
	if err := s.validate.Struct(inp); err != nil {
		s.logger.Warn("register validation failed", zap.Error(err))
		return nil, status.Errorf(codes.InvalidArgument, "invalid input: %v", err)
	}

	// T-02-01: bcrypt cost 12 — never MD5/SHA for password storage
	hashBytes, err := bcrypt.GenerateFromPassword([]byte(inp.Password), bcryptCost)
	if err != nil {
		s.logger.Error("bcrypt hash failed", zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to process password")
	}

	userID, err := s.repo.CreateUser(ctx, inp.Email, inp.Username, string(hashBytes))
	if err != nil {
		// Map any persistence error to AlreadyExists (duplicate email/username)
		s.logger.Warn("create user failed", zap.Error(err))
		return nil, status.Error(codes.AlreadyExists, "email or username already registered")
	}

	accessToken, err := token.SignAccessToken(s.jwtSecret, userID, inp.Email, inp.Username)
	if err != nil {
		s.logger.Error("sign access token failed", zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to issue token")
	}

	s.logger.Info("user registered", zap.String("user_id", userID))
	return &authv1.RegisterResponse{
		AccessToken: accessToken,
		UserId:      userID,
	}, nil
}

// Login authenticates a user and returns a JWT access token plus an opaque
// refresh token stored in Redis with a 7-day TTL.
func (s *AuthServer) Login(ctx context.Context, req *authv1.LoginRequest) (*authv1.LoginResponse, error) {
	inp := loginInput{
		Email:    req.GetEmail(),
		Password: req.GetPassword(),
	}
	if err := s.validate.Struct(inp); err != nil {
		s.logger.Warn("login validation failed", zap.Error(err))
		return nil, status.Errorf(codes.InvalidArgument, "invalid input: %v", err)
	}

	user, err := s.repo.GetUserByEmail(ctx, inp.Email)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			// T-02-09: same response as wrong password — no user enumeration
			return nil, status.Error(codes.Unauthenticated, "invalid credentials")
		}
		s.logger.Error("get user by email failed", zap.Error(err))
		return nil, status.Error(codes.Internal, "authentication failed")
	}

	// Constant-time comparison protects against timing attacks
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(inp.Password)); err != nil {
		// T-02-09: same error message as user-not-found
		return nil, status.Error(codes.Unauthenticated, "invalid credentials")
	}

	accessToken, err := token.SignAccessToken(s.jwtSecret, user.ID, user.Email, user.Username)
	if err != nil {
		s.logger.Error("sign access token failed", zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to issue token")
	}

	// T-02-03: refresh token is 32 crypto/rand bytes → hex (NOT a JWT)
	refreshHex, err := generateRefreshToken()
	if err != nil {
		s.logger.Error("generate refresh token failed", zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to generate session")
	}

	// T-02-04: store with 7-day TTL using "refresh:token:" prefix (refreshTokenKeyPfx)
	// The TokenStore implementation applies refreshTokenKeyPfx + tokenHex as the Redis key
	if err := s.tokens.StoreRefreshToken(ctx, refreshHex, user.ID); err != nil {
		s.logger.Error("store refresh token failed", zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to persist session")
	}

	s.logger.Info("user logged in", zap.String("user_id", user.ID))
	return &authv1.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshHex,
		UserId:       user.ID,
	}, nil
}

// generateRefreshToken creates a cryptographically random 32-byte opaque token
// encoded as a hexadecimal string. Uses crypto/rand (T-02-03: not math/rand).
func generateRefreshToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// Logout invalidates a user's session by deleting the refresh token from Redis.
// The refresh_token field must be non-empty; an empty value returns InvalidArgument.
// After logout, any attempt to use the same refresh token returns Unauthenticated
// (T-02-05: Redis DEL makes the token non-replayable).
func (s *AuthServer) Logout(ctx context.Context, req *authv1.LogoutRequest) (*authv1.LogoutResponse, error) {
	if req.GetRefreshToken() == "" {
		return nil, status.Error(codes.InvalidArgument, "refresh_token is required")
	}
	if err := s.tokens.DeleteRefreshToken(ctx, req.GetRefreshToken()); err != nil {
		s.logger.Error("failed to delete refresh token", zap.Error(err))
		return nil, status.Error(codes.Internal, "logout failed")
	}
	return &authv1.LogoutResponse{}, nil
}

// RefreshToken exchanges a valid opaque refresh token for a new JWT access token.
// The refresh token is looked up in Redis; if missing or expired, Unauthenticated
// is returned. A user lookup ensures the account still exists before re-signing.
// This implements the non-replayable session lifecycle (T-02-03, T-02-04):
//   - The access token is re-signed with 15-min TTL (T-02-04: no extended access lifetime)
//   - The refresh token remains valid until Logout or 7-day expiry
func (s *AuthServer) RefreshToken(ctx context.Context, req *authv1.RefreshTokenRequest) (*authv1.RefreshTokenResponse, error) {
	if req.GetRefreshToken() == "" {
		return nil, status.Error(codes.InvalidArgument, "refresh_token is required")
	}

	// T-02-03: GetRefreshToken returns ErrNotFound after Logout (Redis DEL)
	userID, err := s.tokens.GetRefreshToken(ctx, req.GetRefreshToken())
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid or expired refresh token")
	}

	// Re-verify user still exists before issuing new token
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		s.logger.Error("user not found for refresh", zap.String("user_id", userID), zap.Error(err))
		return nil, status.Error(codes.Unauthenticated, "invalid refresh token")
	}

	// T-02-04: new access token has same 15-min TTL — refresh does not extend it
	accessToken, err := token.SignAccessToken(s.jwtSecret, user.ID, user.Email, user.Username)
	if err != nil {
		s.logger.Error("sign access token failed during refresh", zap.String("user_id", userID), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to sign token")
	}

	return &authv1.RefreshTokenResponse{AccessToken: accessToken}, nil
}

// ValidateToken verifies a JWT access token and returns the embedded UserClaims.
// T-02-06: ParseAccessToken verifies signature + exp + alg before returning claims.
// An empty token returns InvalidArgument; an invalid or expired token returns Unauthenticated.
// ValidateToken is gRPC-only (no HTTP gateway binding) — called by other microservices.
func (s *AuthServer) ValidateToken(ctx context.Context, req *authv1.ValidateTokenRequest) (*authv1.ValidateTokenResponse, error) {
	if req.GetAccessToken() == "" {
		return nil, status.Error(codes.InvalidArgument, "access_token is required")
	}
	// T-02-06: ParseAccessToken verifies signature + exp + alg=none rejection
	claims, err := token.ParseAccessToken(s.jwtSecret, req.GetAccessToken())
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid or expired token")
	}
	return &authv1.ValidateTokenResponse{
		Claims: &authv1.UserClaims{
			UserId:   claims.UserID,
			Email:    claims.Email,
			Username: claims.Username,
		},
	}, nil
}

// GetUser retrieves public user metadata (username, account creation date) by user ID.
// Used by other services (e.g., posts/profiles) to enrich responses with user display info.
// Returns NotFound if the user_id does not match any row.
// T-04-12: response only includes user_id, username, created_at — no email, no password_hash.
func (s *AuthServer) GetUser(ctx context.Context, req *authv1.GetUserRequest) (*authv1.GetUserResponse, error) {
	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	user, err := s.repo.GetUserByID(ctx, req.GetUserId())
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, status.Error(codes.NotFound, "user not found")
		}
		s.logger.Error("get user by id failed", zap.String("user_id", req.GetUserId()), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to retrieve user")
	}

	return &authv1.GetUserResponse{
		UserId:    user.ID,
		Username:  user.Username,
		CreatedAt: timestamppb.New(user.CreatedAt),
	}, nil
}
