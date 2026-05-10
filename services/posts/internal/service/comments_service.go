package service

import (
	"context"
	"errors"
	"sort"

	commentsv1 "github.com/dthoesen/reddit-clone/gen/go/comments/v1"
	"github.com/dthoesen/reddit-clone/services/posts/internal/events"
	"github.com/dthoesen/reddit-clone/services/posts/internal/repository"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// CommentsServer implements the gRPC CommentsServiceServer interface.
type CommentsServer struct {
	commentsv1.UnimplementedCommentsServiceServer
	commentRepo   repository.CommentsRepository
	postRepo      repository.PostRepository
	communityRepo repository.CommunityRepository
	producer      *events.EventProducer
	logger        *zap.Logger
	validate      *validator.Validate
}

// NewCommentsServer constructs a CommentsServer with all dependencies injected.
func NewCommentsServer(commentRepo repository.CommentsRepository, communityRepo repository.CommunityRepository, postRepo repository.PostRepository, producer *events.EventProducer, logger *zap.Logger) *CommentsServer {
	return &CommentsServer{
		commentRepo:   commentRepo,
		postRepo:      postRepo,
		communityRepo: communityRepo,
		producer:      producer,
		logger:        logger,
		validate:      validator.New(),
	}
}

// createCommentInput holds validated fields for a CreateComment request.
type createCommentInput struct {
	Body   string `validate:"required,max=10000"`
	PostID string `validate:"required"`
}

// CreateComment creates a top-level or reply comment on a post.
// Requires X-User-ID header (T-04-01 accepted risk until Phase 8).
// T-04-04: depth is stored at insert time; service rejects depth >= 8 before INSERT.
func (s *CommentsServer) CreateComment(ctx context.Context, req *commentsv1.CreateCommentRequest) (*commentsv1.CreateCommentResponse, error) {
	userID, err := extractUserID(ctx)
	if err != nil {
		return nil, err
	}

	inp := createCommentInput{
		Body:   req.GetBody(),
		PostID: req.GetPostId(),
	}
	if err := s.validate.Struct(inp); err != nil {
		s.logger.Warn("create comment validation failed", zap.Error(err))
		return nil, status.Errorf(codes.InvalidArgument, "invalid input: %v", err)
	}

	// Determine depth and parent comment ID
	var parentCommentID *string
	depth := 0

	if p := req.GetParentCommentId(); p != "" {
		// Fetch parent to validate existence and depth
		parent, err := s.commentRepo.GetComment(ctx, p)
		if err != nil {
			if errors.Is(err, repository.ErrCommentNotFound) {
				return nil, status.Error(codes.NotFound, "parent comment not found")
			}
			s.logger.Error("get parent comment failed", zap.String("parent_id", p), zap.Error(err))
			return nil, status.Error(codes.Internal, "failed to get parent comment")
		}

		// T-04-04: enforce maximum depth
		if parent.Depth >= 8 {
			return nil, status.Error(codes.InvalidArgument, "maximum comment depth reached")
		}

		depth = parent.Depth + 1
		parentCommentID = &p
	}

	// MOD-03: banned users cannot create comments (T-07-03) — look up post to get community_id
	postForBan, err := s.postRepo.GetPost(ctx, inp.PostID)
	if err != nil {
		if errors.Is(err, repository.ErrPostNotFound) {
			return nil, status.Error(codes.NotFound, "post not found")
		}
		s.logger.Error("get post for ban check failed", zap.String("post_id", inp.PostID), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to get post")
	}
	banned, err := s.communityRepo.IsBanned(ctx, postForBan.CommunityID, userID)
	if err != nil {
		s.logger.Error("IsBanned check failed",
			zap.String("community_id", postForBan.CommunityID),
			zap.String("user_id", userID),
			zap.Error(err),
		)
		return nil, status.Error(codes.Internal, "failed to check ban status")
	}
	if banned {
		return nil, status.Error(codes.PermissionDenied, "you are banned from this community")
	}

	comment, err := s.commentRepo.CreateComment(ctx, inp.PostID, parentCommentID, userID, inp.Body, depth)
	if err != nil {
		s.logger.Error("create comment failed",
			zap.String("post_id", inp.PostID),
			zap.String("author_id", userID),
			zap.Error(err),
		)
		return nil, status.Error(codes.Internal, "failed to create comment")
	}

	// Resolve post_author_id for downstream notification consumer (NOTF-01).
	// WR-04: reuse postForBan (already fetched above) — avoid a second GetPost round-trip.
	postAuthorID := postForBan.AuthorID

	// Resolve parent_comment_author_id for downstream notification consumer (NOTF-02)
	parentCommentAuthorID := ""
	if comment.ParentCommentID != nil {
		if parent, err := s.commentRepo.GetComment(ctx, *comment.ParentCommentID); err == nil {
			parentCommentAuthorID = parent.AuthorID
		}
	}

	// Publish event for downstream consumers (e.g., search indexer, notification service)
	s.producer.Produce(ctx, "comment.created", comment.ID, map[string]any{
		"type":                     "comment.created",
		"comment_id":               comment.ID,
		"post_id":                  comment.PostID,
		"author_id":                comment.AuthorID,
		"body":                     comment.Body,
		"parent_comment_id":        safeDeref(comment.ParentCommentID),
		"post_author_id":           postAuthorID,
		"parent_comment_author_id": parentCommentAuthorID,
	})

	s.logger.Info("comment created",
		zap.String("comment_id", comment.ID),
		zap.String("post_id", inp.PostID),
		zap.String("author_id", userID),
		zap.Int("depth", depth),
	)

	return &commentsv1.CreateCommentResponse{
		Comment: commentToProto(comment),
	}, nil
}

// GetCommentTree returns a flat list of all comments for a post, with top-level
// comments sorted by the requested sort order and replies ordered by created_at ASC.
// Soft-deleted comments are included in the tree but with body=[deleted] and author="".
func (s *CommentsServer) GetCommentTree(ctx context.Context, req *commentsv1.GetCommentTreeRequest) (*commentsv1.GetCommentTreeResponse, error) {
	if req.GetPostId() == "" {
		return nil, status.Error(codes.InvalidArgument, "post_id is required")
	}

	allComments, err := s.commentRepo.GetCommentTree(ctx, req.GetPostId())
	if err != nil {
		s.logger.Error("get comment tree failed", zap.String("post_id", req.GetPostId()), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to get comment tree")
	}

	// Separate top-level and replies
	var topLevel []*repository.Comment
	repliesByParent := make(map[string][]*repository.Comment)

	for _, c := range allComments {
		if c.ParentCommentID == nil {
			topLevel = append(topLevel, c)
		} else {
			pid := *c.ParentCommentID
			repliesByParent[pid] = append(repliesByParent[pid], c)
		}
	}

	// Sort top-level comments by the requested sort order
	sortOrder := req.GetSort()
	sort.SliceStable(topLevel, func(i, j int) bool {
		a, b := topLevel[i], topLevel[j]
		switch sortOrder {
		case commentsv1.CommentSortOrder_COMMENT_SORT_ORDER_NEW:
			if a.CreatedAt.Equal(b.CreatedAt) {
				return a.ID > b.ID
			}
			return a.CreatedAt.After(b.CreatedAt)
		case commentsv1.CommentSortOrder_COMMENT_SORT_ORDER_TOP:
			if a.Score == b.Score {
				return a.ID > b.ID
			}
			return a.Score > b.Score
		case commentsv1.CommentSortOrder_COMMENT_SORT_ORDER_CONTROVERSIAL:
			if a.ControversialScore == b.ControversialScore {
				return a.ID > b.ID
			}
			return a.ControversialScore > b.ControversialScore
		default: // BEST or UNSPECIFIED
			if a.BestScore == b.BestScore {
				return a.ID > b.ID
			}
			return a.BestScore > b.BestScore
		}
	})

	// Build the flat list with depth-first order: top-level then its descendants
	result := make([]*commentsv1.Comment, 0, len(allComments))
	for _, tl := range topLevel {
		result = append(result, applyDeleteMaskAndConvert(tl))
		result = appendReplies(result, tl.ID, repliesByParent)
	}

	return &commentsv1.GetCommentTreeResponse{
		Comments: result,
	}, nil
}

// appendReplies recursively appends replies for a parent comment in depth-first order.
// Replies are already sorted by created_at ASC from the CTE.
func appendReplies(result []*commentsv1.Comment, parentID string, repliesByParent map[string][]*repository.Comment) []*commentsv1.Comment {
	replies, ok := repliesByParent[parentID]
	if !ok {
		return result
	}
	for _, reply := range replies {
		result = append(result, applyDeleteMaskAndConvert(reply))
		result = appendReplies(result, reply.ID, repliesByParent)
	}
	return result
}

// applyDeleteMaskAndConvert converts a repository Comment to a proto Comment,
// masking deleted comment content per D-09: body=[deleted], author_id="" but
// the comment node is kept in the list to preserve tree structure.
// T-07-05: moderator-removed comments show body=[removed], author_id="" (same masking principle).
func applyDeleteMaskAndConvert(c *repository.Comment) *commentsv1.Comment {
	proto := commentToProto(c)
	if c.IsDeleted || c.IsRemoved {
		if c.IsDeleted {
			proto.Body = "[deleted]"
		} else {
			proto.Body = "[removed]"
		}
		proto.AuthorId = ""
	}
	return proto
}

// UpdateComment updates the body of a comment owned by the authenticated user.
// Requires X-User-ID header.
// T-04-03: author check prevents unauthorized edits.
func (s *CommentsServer) UpdateComment(ctx context.Context, req *commentsv1.UpdateCommentRequest) (*commentsv1.UpdateCommentResponse, error) {
	userID, err := extractUserID(ctx)
	if err != nil {
		return nil, err
	}

	if req.GetCommentId() == "" {
		return nil, status.Error(codes.InvalidArgument, "comment_id is required")
	}

	// Fetch comment to check authorship and deletion status
	existing, err := s.commentRepo.GetComment(ctx, req.GetCommentId())
	if err != nil {
		if errors.Is(err, repository.ErrCommentNotFound) {
			return nil, status.Error(codes.NotFound, "comment not found")
		}
		s.logger.Error("get comment for update failed", zap.String("comment_id", req.GetCommentId()), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to get comment")
	}

	// T-04-03: only the author can edit
	if existing.AuthorID != userID {
		return nil, status.Error(codes.PermissionDenied, "only the author can edit this comment")
	}

	// Deleted or moderator-removed comments cannot be edited (WR-01)
	if existing.IsDeleted || existing.IsRemoved {
		return nil, status.Error(codes.NotFound, "comment not found")
	}

	updated, err := s.commentRepo.UpdateComment(ctx, req.GetCommentId(), req.GetBody())
	if err != nil {
		if errors.Is(err, repository.ErrCommentNotFound) {
			return nil, status.Error(codes.NotFound, "comment not found")
		}
		s.logger.Error("update comment failed", zap.String("comment_id", req.GetCommentId()), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to update comment")
	}

	return &commentsv1.UpdateCommentResponse{
		Comment: commentToProto(updated),
	}, nil
}

// DeleteComment soft-deletes a comment owned by the authenticated user.
// Body is set to [deleted] in subsequent GetCommentTree responses.
// Children are preserved in the tree.
// Requires X-User-ID header.
// T-04-03: author check prevents unauthorized deletions.
func (s *CommentsServer) DeleteComment(ctx context.Context, req *commentsv1.DeleteCommentRequest) (*commentsv1.DeleteCommentResponse, error) {
	userID, err := extractUserID(ctx)
	if err != nil {
		return nil, err
	}

	if req.GetCommentId() == "" {
		return nil, status.Error(codes.InvalidArgument, "comment_id is required")
	}

	// Fetch comment to check authorship
	existing, err := s.commentRepo.GetComment(ctx, req.GetCommentId())
	if err != nil {
		if errors.Is(err, repository.ErrCommentNotFound) {
			return nil, status.Error(codes.NotFound, "comment not found")
		}
		s.logger.Error("get comment for delete failed", zap.String("comment_id", req.GetCommentId()), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to get comment")
	}

	// T-04-03: only the author can delete
	if existing.AuthorID != userID {
		return nil, status.Error(codes.PermissionDenied, "only the author can delete this comment")
	}

	if err := s.commentRepo.DeleteComment(ctx, req.GetCommentId()); err != nil {
		s.logger.Error("delete comment failed", zap.String("comment_id", req.GetCommentId()), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to delete comment")
	}

	// Publish event for downstream consumers
	s.producer.Produce(ctx, "comment.deleted", req.GetCommentId(), map[string]any{
		"type":       "comment.deleted",
		"comment_id": req.GetCommentId(),
		"post_id":    existing.PostID,
		"author_id":  existing.AuthorID,
	})

	s.logger.Info("comment deleted",
		zap.String("comment_id", req.GetCommentId()),
		zap.String("post_id", existing.PostID),
		zap.String("author_id", userID),
	)

	return &commentsv1.DeleteCommentResponse{}, nil
}

// commentToProto converts a repository Comment to the proto Comment message.
func commentToProto(c *repository.Comment) *commentsv1.Comment {
	proto := &commentsv1.Comment{
		Id:                 c.ID,
		PostId:             c.PostID,
		AuthorId:           c.AuthorID,
		Body:               c.Body,
		Upvotes:            int32(c.Upvotes),
		Downvotes:          int32(c.Downvotes),
		Score:              int32(c.Score),
		BestScore:          float32(c.BestScore),
		ControversialScore: float32(c.ControversialScore),
		Depth:              int32(c.Depth),
		IsDeleted:          c.IsDeleted,
		CreatedAt:          timestamppb.New(c.CreatedAt),
	}

	if c.ParentCommentID != nil {
		proto.ParentCommentId = *c.ParentCommentID
	}
	if c.EditedAt != nil {
		proto.EditedAt = timestamppb.New(*c.EditedAt)
	}

	// T-07-05: map moderation removal flag
	proto.IsRemoved = c.IsRemoved

	return proto
}

// safeDeref dereferences a *string and returns "" if nil.
func safeDeref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
