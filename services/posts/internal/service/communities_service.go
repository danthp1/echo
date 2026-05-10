package service

import (
	"context"
	"regexp"
	"strings"

	communitiesv1 "github.com/dthoesen/reddit-clone/gen/go/communities/v1"
	"github.com/dthoesen/reddit-clone/services/posts/internal/events"
	"github.com/dthoesen/reddit-clone/services/posts/internal/repository"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// CommunitiesServer implements the gRPC CommunitiesServiceServer interface.
type CommunitiesServer struct {
	communitiesv1.UnimplementedCommunitiesServiceServer
	repo     repository.CommunityRepository
	producer *events.EventProducer
	logger   *zap.Logger
	validate *validator.Validate
}

// NewCommunitiesServer constructs a CommunitiesServer with all dependencies injected.
func NewCommunitiesServer(repo repository.CommunityRepository, producer *events.EventProducer, logger *zap.Logger) *CommunitiesServer {
	return &CommunitiesServer{
		repo:     repo,
		producer: producer,
		logger:   logger,
		validate: validator.New(),
	}
}

// createCommunityInput holds the validated fields for a CreateCommunity request.
type createCommunityInput struct {
	Name        string `validate:"required,min=3,max=21"`
	Description string `validate:"max=500"`
}

// nonAlphanumRe matches any character that is not a letter, digit, or hyphen.
var nonAlphanumRe = regexp.MustCompile(`[^a-z0-9]+`)

// slugify converts a community name to a URL-safe slug.
// It lowercases the name and replaces non-alphanumeric characters with "-".
func slugify(name string) string {
	lower := strings.ToLower(name)
	slug := nonAlphanumRe.ReplaceAllString(lower, "-")
	// Trim leading/trailing hyphens
	slug = strings.Trim(slug, "-")
	return slug
}

// CreateCommunity creates a new community and auto-assigns the creator as moderator.
// Requires X-User-ID header (T-03: authenticated write operation).
func (s *CommunitiesServer) CreateCommunity(ctx context.Context, req *communitiesv1.CreateCommunityRequest) (*communitiesv1.CreateCommunityResponse, error) {
	userID, err := extractUserID(ctx)
	if err != nil {
		return nil, err
	}

	inp := createCommunityInput{
		Name:        req.GetName(),
		Description: req.GetDescription(),
	}
	if err := s.validate.Struct(inp); err != nil {
		s.logger.Warn("create community validation failed", zap.Error(err))
		return nil, status.Errorf(codes.InvalidArgument, "invalid input: %v", err)
	}

	slug := slugify(inp.Name)
	community, err := s.repo.CreateCommunity(ctx, inp.Name, slug, inp.Description, userID)
	if err != nil {
		errStr := err.Error()
		if strings.Contains(errStr, "duplicate") || strings.Contains(errStr, "unique") {
			return nil, status.Error(codes.AlreadyExists, "community name or slug already taken")
		}
		s.logger.Error("create community failed", zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to create community")
	}

	// Publish event for downstream consumers (e.g., search indexer)
	s.producer.Produce(ctx, "posts.events", community.ID, map[string]any{
		"type":         "community.created",
		"community_id": community.ID,
		"name":         community.Name,
		"slug":         community.Slug,
		"creator_id":   community.CreatorID,
		"description":  community.Description,
	})

	s.logger.Info("community created",
		zap.String("community_id", community.ID),
		zap.String("creator_id", userID),
	)

	return &communitiesv1.CreateCommunityResponse{
		Community: communityToProto(community),
	}, nil
}

// GetCommunity retrieves a community by slug. Guest-accessible — no auth required.
func (s *CommunitiesServer) GetCommunity(ctx context.Context, req *communitiesv1.GetCommunityRequest) (*communitiesv1.GetCommunityResponse, error) {
	if req.GetSlug() == "" {
		return nil, status.Error(codes.InvalidArgument, "slug is required")
	}

	community, err := s.repo.GetCommunity(ctx, req.GetSlug())
	if err != nil {
		if err == repository.ErrCommunityNotFound {
			return nil, status.Error(codes.NotFound, "community not found")
		}
		s.logger.Error("get community failed", zap.String("slug", req.GetSlug()), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to get community")
	}

	return &communitiesv1.GetCommunityResponse{
		Community: communityToProto(community),
	}, nil
}

// JoinCommunity adds the authenticated user as a member of the community.
// Requires X-User-ID header (T-03: authenticated write operation).
func (s *CommunitiesServer) JoinCommunity(ctx context.Context, req *communitiesv1.JoinCommunityRequest) (*communitiesv1.JoinCommunityResponse, error) {
	userID, err := extractUserID(ctx)
	if err != nil {
		return nil, err
	}

	if req.GetCommunityId() == "" {
		return nil, status.Error(codes.InvalidArgument, "community_id is required")
	}

	if err := s.repo.JoinCommunity(ctx, req.GetCommunityId(), userID); err != nil {
		if err == repository.ErrAlreadyMember {
			return nil, status.Error(codes.AlreadyExists, "already a member of this community")
		}
		s.logger.Error("join community failed",
			zap.String("community_id", req.GetCommunityId()),
			zap.String("user_id", userID),
			zap.Error(err),
		)
		return nil, status.Error(codes.Internal, "failed to join community")
	}

	return &communitiesv1.JoinCommunityResponse{}, nil
}

// LeaveCommunity removes the authenticated user from the community.
// Requires X-User-ID header (T-03: authenticated write operation).
func (s *CommunitiesServer) LeaveCommunity(ctx context.Context, req *communitiesv1.LeaveCommunityRequest) (*communitiesv1.LeaveCommunityResponse, error) {
	userID, err := extractUserID(ctx)
	if err != nil {
		return nil, err
	}

	if req.GetCommunityId() == "" {
		return nil, status.Error(codes.InvalidArgument, "community_id is required")
	}

	if err := s.repo.LeaveCommunity(ctx, req.GetCommunityId(), userID); err != nil {
		if err == repository.ErrNotMember {
			return nil, status.Error(codes.NotFound, "not a member of this community")
		}
		s.logger.Error("leave community failed",
			zap.String("community_id", req.GetCommunityId()),
			zap.String("user_id", userID),
			zap.Error(err),
		)
		return nil, status.Error(codes.Internal, "failed to leave community")
	}

	return &communitiesv1.LeaveCommunityResponse{}, nil
}

// BanUser bans a user from a community.
// T-07-01: only moderators may ban users.
func (s *CommunitiesServer) BanUser(ctx context.Context, req *communitiesv1.BanUserRequest) (*communitiesv1.BanUserResponse, error) {
	userID, err := extractUserID(ctx)
	if err != nil {
		return nil, err
	}

	if req.GetCommunityId() == "" || req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "community_id and user_id are required")
	}

	isMod, err := s.repo.IsModerator(ctx, req.GetCommunityId(), userID)
	if err != nil {
		s.logger.Error("IsModerator check failed",
			zap.String("community_id", req.GetCommunityId()),
			zap.String("user_id", userID),
			zap.Error(err),
		)
		return nil, status.Error(codes.Internal, "failed to check moderator status")
	}
	if !isMod {
		return nil, status.Error(codes.PermissionDenied, "only moderators can ban users")
	}

	// CR-05: prevent moderators from banning themselves
	if req.GetUserId() == userID {
		return nil, status.Error(codes.InvalidArgument, "moderators cannot ban themselves")
	}

	if err := s.repo.BanUser(ctx, req.GetCommunityId(), req.GetUserId(), userID, req.GetReason()); err != nil {
		s.logger.Error("ban user failed",
			zap.String("community_id", req.GetCommunityId()),
			zap.String("target_user_id", req.GetUserId()),
			zap.Error(err),
		)
		return nil, status.Error(codes.Internal, "failed to ban user")
	}

	return &communitiesv1.BanUserResponse{}, nil
}

// UnbanUser removes a ban on a user from a community.
// T-07-01: only moderators may unban users.
func (s *CommunitiesServer) UnbanUser(ctx context.Context, req *communitiesv1.UnbanUserRequest) (*communitiesv1.UnbanUserResponse, error) {
	userID, err := extractUserID(ctx)
	if err != nil {
		return nil, err
	}

	if req.GetCommunityId() == "" || req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "community_id and user_id are required")
	}

	isMod, err := s.repo.IsModerator(ctx, req.GetCommunityId(), userID)
	if err != nil {
		s.logger.Error("IsModerator check failed",
			zap.String("community_id", req.GetCommunityId()),
			zap.String("user_id", userID),
			zap.Error(err),
		)
		return nil, status.Error(codes.Internal, "failed to check moderator status")
	}
	if !isMod {
		return nil, status.Error(codes.PermissionDenied, "only moderators can unban users")
	}

	if err := s.repo.UnbanUser(ctx, req.GetCommunityId(), req.GetUserId()); err != nil {
		s.logger.Error("unban user failed",
			zap.String("community_id", req.GetCommunityId()),
			zap.String("target_user_id", req.GetUserId()),
			zap.Error(err),
		)
		return nil, status.Error(codes.Internal, "failed to unban user")
	}

	return &communitiesv1.UnbanUserResponse{}, nil
}

// UpdateCommunity updates the description of a community.
// T-07-01: only moderators may update community details.
func (s *CommunitiesServer) UpdateCommunity(ctx context.Context, req *communitiesv1.UpdateCommunityRequest) (*communitiesv1.UpdateCommunityResponse, error) {
	userID, err := extractUserID(ctx)
	if err != nil {
		return nil, err
	}

	if req.GetCommunityId() == "" {
		return nil, status.Error(codes.InvalidArgument, "community_id is required")
	}

	isMod, err := s.repo.IsModerator(ctx, req.GetCommunityId(), userID)
	if err != nil {
		s.logger.Error("IsModerator check failed",
			zap.String("community_id", req.GetCommunityId()),
			zap.String("user_id", userID),
			zap.Error(err),
		)
		return nil, status.Error(codes.Internal, "failed to check moderator status")
	}
	if !isMod {
		return nil, status.Error(codes.PermissionDenied, "only moderators can update community")
	}

	community, err := s.repo.UpdateCommunity(ctx, req.GetCommunityId(), req.GetDescription())
	if err != nil {
		if err == repository.ErrCommunityNotFound {
			return nil, status.Error(codes.NotFound, "community not found")
		}
		s.logger.Error("update community failed",
			zap.String("community_id", req.GetCommunityId()),
			zap.Error(err),
		)
		return nil, status.Error(codes.Internal, "failed to update community")
	}

	return &communitiesv1.UpdateCommunityResponse{Community: communityToProto(community)}, nil
}

// communityToProto converts a repository Community to the proto Community message.
func communityToProto(c *repository.Community) *communitiesv1.Community {
	return &communitiesv1.Community{
		Id:          c.ID,
		Name:        c.Name,
		Slug:        c.Slug,
		Description: c.Description,
		CreatorId:   c.CreatorID,
		MemberCount: int32(c.MemberCount),
		CreatedAt:   timestamppb.New(c.CreatedAt),
	}
}
