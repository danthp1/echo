package service

import (
	"context"

	authv1 "github.com/dthoesen/reddit-clone/gen/go/auth/v1"
	commentsv1 "github.com/dthoesen/reddit-clone/gen/go/comments/v1"
	postsv1 "github.com/dthoesen/reddit-clone/gen/go/posts/v1"
	"github.com/dthoesen/reddit-clone/services/posts/internal/repository"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// ProfilesServer implements the gRPC ProfilesServiceServer interface.
// It aggregates data from post and comment repositories and makes a
// gRPC call to the auth service for user display metadata.
type ProfilesServer struct {
	commentsv1.UnimplementedProfilesServiceServer
	postRepo    repository.PostRepository
	commentRepo repository.CommentsRepository
	authClient  authv1.AuthServiceClient // gRPC client to auth service
	logger      *zap.Logger
}

// NewProfilesServer constructs a ProfilesServer with all dependencies injected.
func NewProfilesServer(
	postRepo repository.PostRepository,
	commentRepo repository.CommentsRepository,
	authClient authv1.AuthServiceClient,
	logger *zap.Logger,
) *ProfilesServer {
	return &ProfilesServer{
		postRepo:    postRepo,
		commentRepo: commentRepo,
		authClient:  authClient,
		logger:      logger,
	}
}

// GetUserProfile returns aggregated profile data for a user:
// post karma (sum of post scores), comment karma (sum of comment scores),
// username, and account creation date (from auth service).
// T-04-11: auth service unavailability is handled gracefully — karma is
// still returned even if the auth call fails.
func (s *ProfilesServer) GetUserProfile(ctx context.Context, req *commentsv1.GetUserProfileRequest) (*commentsv1.GetUserProfileResponse, error) {
	userID := req.GetUserId()
	if userID == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	// Fetch post karma from posts table
	postKarma, err := s.postRepo.GetPostKarma(ctx, userID)
	if err != nil {
		s.logger.Error("get post karma failed", zap.String("user_id", userID), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to get post karma")
	}

	// Fetch comment karma from comments table
	commentKarma, err := s.commentRepo.GetCommentKarma(ctx, userID)
	if err != nil {
		s.logger.Error("get comment karma failed", zap.String("user_id", userID), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to get comment karma")
	}

	// Fetch username and created_at from auth service
	// T-04-11: graceful degradation — if auth service is unavailable, return empty username
	var username string
	var createdAt *timestamppb.Timestamp

	authResp, err := s.authClient.GetUser(ctx, &authv1.GetUserRequest{UserId: userID})
	if err != nil {
		// Log warning but do not fail the profile request
		s.logger.Warn("auth service GetUser call failed — returning profile without username",
			zap.String("user_id", userID),
			zap.Error(err),
		)
	} else {
		username = authResp.GetUsername()
		createdAt = authResp.GetCreatedAt()
	}

	return &commentsv1.GetUserProfileResponse{
		UserId:       userID,
		Username:     username,
		PostKarma:    int32(postKarma),
		CommentKarma: int32(commentKarma),
		CreatedAt:    createdAt,
	}, nil
}

// ListUserPosts returns a cursor-paginated list of non-deleted posts by a user.
// T-04-10: limit is hard-capped at 50 (denial-of-service mitigation).
func (s *ProfilesServer) ListUserPosts(ctx context.Context, req *commentsv1.ListUserPostsRequest) (*commentsv1.ListUserPostsResponse, error) {
	userID := req.GetUserId()
	if userID == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	// T-04-10: enforce limit bounds
	limit := int(req.GetLimit())
	if limit <= 0 || limit > 50 {
		limit = 25
	}

	cursorValue, cursorID, err := DecodeCursor(req.GetCursor())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid cursor")
	}

	// Fetch limit+1 to detect whether another page exists
	posts, err := s.postRepo.ListUserPosts(ctx, userID, cursorValue, cursorID, limit+1)
	if err != nil {
		s.logger.Error("list user posts failed", zap.String("user_id", userID), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to list user posts")
	}

	hasMore := len(posts) > limit
	if hasMore {
		posts = posts[:limit]
	}

	var nextCursor string
	if hasMore && len(posts) > 0 {
		last := posts[len(posts)-1]
		nextCursor = EncodeNewCursor(last.CreatedAt, last.ID)
	}

	protoPosts := make([]*postsv1.Post, len(posts))
	for i, p := range posts {
		protoPosts[i] = postToProto(p)
	}

	return &commentsv1.ListUserPostsResponse{
		Posts:      protoPosts,
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}, nil
}

// ListUserComments returns a cursor-paginated list of non-deleted comments by a user.
// T-04-10: limit is hard-capped at 50 (denial-of-service mitigation).
func (s *ProfilesServer) ListUserComments(ctx context.Context, req *commentsv1.ListUserCommentsRequest) (*commentsv1.ListUserCommentsResponse, error) {
	userID := req.GetUserId()
	if userID == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	// T-04-10: enforce limit bounds
	limit := int(req.GetLimit())
	if limit <= 0 || limit > 50 {
		limit = 25
	}

	cursorValue, cursorID, err := DecodeCursor(req.GetCursor())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid cursor")
	}

	// Fetch limit+1 to detect whether another page exists
	comments, err := s.commentRepo.ListUserComments(ctx, userID, cursorValue, cursorID, limit+1)
	if err != nil {
		s.logger.Error("list user comments failed", zap.String("user_id", userID), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to list user comments")
	}

	hasMore := len(comments) > limit
	if hasMore {
		comments = comments[:limit]
	}

	var nextCursor string
	if hasMore && len(comments) > 0 {
		last := comments[len(comments)-1]
		nextCursor = EncodeNewCursor(last.CreatedAt, last.ID)
	}

	protoComments := make([]*commentsv1.Comment, len(comments))
	for i, c := range comments {
		protoComments[i] = commentToProto(c)
	}

	return &commentsv1.ListUserCommentsResponse{
		Comments:   protoComments,
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}, nil
}
