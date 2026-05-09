package service

import (
	"context"
	"errors"
	"math"

	commentsv1 "github.com/dthoesen/reddit-clone/gen/go/comments/v1"
	"github.com/dthoesen/reddit-clone/services/posts/internal/events"
	"github.com/dthoesen/reddit-clone/services/posts/internal/repository"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// wilsonZ is the z-score for 95% confidence interval, used in the Wilson score formula.
const wilsonZ = 1.96

// CommentVotesServer implements the gRPC CommentVotesServiceServer interface.
// It handles comment vote casting and retrieval with atomic best_score and
// controversial_score recomputation (D-05, D-07).
type CommentVotesServer struct {
	commentsv1.UnimplementedCommentVotesServiceServer
	commentVoteRepo repository.CommentVoteRepository
	commentRepo     repository.CommentsRepository
	producer        *events.EventProducer
	logger          *zap.Logger
}

// NewCommentVotesServer constructs a CommentVotesServer with all dependencies injected.
func NewCommentVotesServer(commentVoteRepo repository.CommentVoteRepository, commentRepo repository.CommentsRepository, producer *events.EventProducer, logger *zap.Logger) *CommentVotesServer {
	return &CommentVotesServer{
		commentVoteRepo: commentVoteRepo,
		commentRepo:     commentRepo,
		producer:        producer,
		logger:          logger,
	}
}

// CastCommentVote upserts a vote for the authenticated user on the given comment.
// Direction UNSPECIFIED removes any existing vote.
// T-04-05: DB-level idempotency via ON CONFLICT (user_id, comment_id).
// T-04-07: bestScore and controversialScore are computed from estimated vote counts
// and passed to the repository which atomically recounts from the votes table in the TX.
func (s *CommentVotesServer) CastCommentVote(ctx context.Context, req *commentsv1.CastCommentVoteRequest) (*commentsv1.CastCommentVoteResponse, error) {
	userID, err := extractUserID(ctx)
	if err != nil {
		return nil, err
	}

	commentID := req.GetCommentId()
	if commentID == "" {
		return nil, status.Error(codes.InvalidArgument, "comment_id is required")
	}

	comment, err := s.commentRepo.GetComment(ctx, commentID)
	if err != nil {
		if errors.Is(err, repository.ErrCommentNotFound) {
			return nil, status.Error(codes.NotFound, "comment not found")
		}
		s.logger.Error("get comment for vote failed", zap.String("comment_id", commentID), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to get comment")
	}
	if comment.IsDeleted {
		return nil, status.Error(codes.NotFound, "comment not found")
	}

	// Direction UNSPECIFIED = remove existing vote
	if req.GetDirection() == commentsv1.VoteDirection_VOTE_DIRECTION_UNSPECIFIED {
		currentVote, err := s.commentVoteRepo.GetVote(ctx, userID, commentID)
		if errors.Is(err, repository.ErrCommentVoteNotFound) || currentVote == nil {
			// No vote to remove — idempotent success
			return &commentsv1.CastCommentVoteResponse{Comment: commentToProto(comment)}, nil
		}
		if err != nil {
			s.logger.Error("get comment vote for removal failed", zap.Error(err))
			return nil, status.Error(codes.Internal, "failed to get current vote")
		}

		// Estimate score after removal for score computation
		scoreAdj := 0
		if currentVote.Direction == "up" {
			scoreAdj = -1
		} else if currentVote.Direction == "down" {
			scoreAdj = 1
		}
		newUpvotes := comment.Upvotes
		newDownvotes := comment.Downvotes
		if currentVote.Direction == "up" {
			newUpvotes = comment.Upvotes + scoreAdj // scoreAdj = -1
		} else {
			newDownvotes = comment.Downvotes - 1
		}
		if newUpvotes < 0 {
			newUpvotes = 0
		}
		if newDownvotes < 0 {
			newDownvotes = 0
		}
		bestScore := computeBestScore(newUpvotes, newDownvotes)
		controversialScore := computeControversialScore(newUpvotes, newDownvotes)

		if err := s.commentVoteRepo.RemoveVote(ctx, userID, commentID, bestScore, controversialScore); err != nil {
			s.logger.Error("remove comment vote failed", zap.String("comment_id", commentID), zap.Error(err))
			return nil, status.Error(codes.Internal, "failed to remove vote")
		}

		updatedComment, _ := s.commentRepo.GetComment(ctx, commentID)
		s.producer.Produce(ctx, "votes.events", commentID, map[string]any{
			"type":       "comment_vote.cast",
			"comment_id": commentID,
			"user_id":    userID,
			"direction":  "none",
		})
		return &commentsv1.CastCommentVoteResponse{Comment: commentToProto(updatedComment)}, nil
	}

	direction := commentVoteDirectionToString(req.GetDirection())

	// Estimate new upvotes/downvotes based on current vote state for score computation.
	// The actual counts are atomically recounted from the votes table in the TX.
	currentVote, _ := s.commentVoteRepo.GetVote(ctx, userID, commentID)
	newUpvotes := comment.Upvotes
	newDownvotes := comment.Downvotes
	if currentVote == nil {
		// New vote
		if direction == "up" {
			newUpvotes++
		} else {
			newDownvotes++
		}
	} else if currentVote.Direction != direction {
		// Direction change: swap +1 new, -1 old
		if direction == "up" {
			newUpvotes++
			newDownvotes--
		} else {
			newDownvotes++
			newUpvotes--
		}
	}
	// Same direction = idempotent; counts unchanged
	if newUpvotes < 0 {
		newUpvotes = 0
	}
	if newDownvotes < 0 {
		newDownvotes = 0
	}

	bestScore := computeBestScore(newUpvotes, newDownvotes)
	controversialScore := computeControversialScore(newUpvotes, newDownvotes)

	if err := s.commentVoteRepo.CastVote(ctx, userID, commentID, direction, bestScore, controversialScore); err != nil {
		s.logger.Error("cast comment vote failed", zap.String("comment_id", commentID), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to cast vote")
	}

	updatedComment, _ := s.commentRepo.GetComment(ctx, commentID)
	s.producer.Produce(ctx, "votes.events", commentID, map[string]any{
		"type":       "comment_vote.cast",
		"comment_id": commentID,
		"user_id":    userID,
		"direction":  direction,
	})

	return &commentsv1.CastCommentVoteResponse{Comment: commentToProto(updatedComment)}, nil
}

// GetCommentVote returns the authenticated user's current vote on the given comment.
// Returns VOTE_DIRECTION_UNSPECIFIED if the user has not voted.
func (s *CommentVotesServer) GetCommentVote(ctx context.Context, req *commentsv1.GetCommentVoteRequest) (*commentsv1.GetCommentVoteResponse, error) {
	userID, err := extractUserID(ctx)
	if err != nil {
		return nil, err
	}

	if req.GetCommentId() == "" {
		return nil, status.Error(codes.InvalidArgument, "comment_id is required")
	}

	vote, err := s.commentVoteRepo.GetVote(ctx, userID, req.GetCommentId())
	if errors.Is(err, repository.ErrCommentVoteNotFound) {
		// No vote — return UNSPECIFIED (not an error)
		return &commentsv1.GetCommentVoteResponse{Direction: commentsv1.VoteDirection_VOTE_DIRECTION_UNSPECIFIED}, nil
	}
	if err != nil {
		s.logger.Error("get comment vote failed", zap.String("comment_id", req.GetCommentId()), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to get vote")
	}

	return &commentsv1.GetCommentVoteResponse{Direction: commentVoteDirectionFromString(vote.Direction)}, nil
}

// computeBestScore implements the Wilson score lower bound formula (z=1.96, 95% CI).
// Used for "best" comment sorting — a Bayesian estimate of the true upvote rate
// that balances confidence with the observed ratio.
// D-05: Wilson score formula for comment ranking.
func computeBestScore(upvotes, downvotes int) float64 {
	n := float64(upvotes + downvotes)
	if n == 0 {
		return 0.0
	}
	pHat := float64(upvotes) / n
	z2 := wilsonZ * wilsonZ
	numerator := pHat + z2/(2*n) - wilsonZ*math.Sqrt((pHat*(1-pHat)+z2/(4*n))/n)
	denominator := 1 + z2/n
	raw := numerator / denominator
	return math.Round(raw*1e7) / 1e7
}

// computeControversialScore ranks comments by engagement controversy.
// High score = many total votes with roughly equal up/down split.
// Formula: total / (|diff| + 1), so balanced votes score higher than lopsided ones.
// D-07: controversial score formula for comment ranking.
func computeControversialScore(upvotes, downvotes int) float64 {
	total := float64(upvotes + downvotes)
	if total == 0 {
		return 0.0
	}
	diff := math.Abs(float64(upvotes - downvotes))
	return math.Round((total/(diff+1))*1e7) / 1e7
}

// commentVoteDirectionToString converts a proto VoteDirection enum to the DB string value.
func commentVoteDirectionToString(d commentsv1.VoteDirection) string {
	if d == commentsv1.VoteDirection_VOTE_DIRECTION_UP {
		return "up"
	}
	return "down"
}

// commentVoteDirectionFromString converts a DB direction string to the proto enum value.
func commentVoteDirectionFromString(d string) commentsv1.VoteDirection {
	switch d {
	case "up":
		return commentsv1.VoteDirection_VOTE_DIRECTION_UP
	case "down":
		return commentsv1.VoteDirection_VOTE_DIRECTION_DOWN
	default:
		return commentsv1.VoteDirection_VOTE_DIRECTION_UNSPECIFIED
	}
}
