package service

import (
	"context"
	"errors"
	"math"

	postsv1 "github.com/dthoesen/reddit-clone/gen/go/posts/v1"
	"github.com/dthoesen/reddit-clone/services/posts/internal/events"
	"github.com/dthoesen/reddit-clone/services/posts/internal/repository"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// VotesServer implements the gRPC VotesServiceServer interface.
type VotesServer struct {
	postsv1.UnimplementedVotesServiceServer
	voteRepo repository.VoteRepository
	postRepo repository.PostRepository
	producer *events.EventProducer
	logger   *zap.Logger
}

// NewVotesServer constructs a VotesServer with all dependencies injected.
func NewVotesServer(voteRepo repository.VoteRepository, postRepo repository.PostRepository, producer *events.EventProducer, logger *zap.Logger) *VotesServer {
	return &VotesServer{
		voteRepo: voteRepo,
		postRepo: postRepo,
		producer: producer,
		logger:   logger,
	}
}

// CastVote upserts a vote for the authenticated user on the given post.
// Direction NONE removes any existing vote.
// T-03-03: DB-level idempotency via ON CONFLICT (user_id, post_id).
// T-03-07: hot_score is estimated from current score+adjustment and corrected on next vote.
func (s *VotesServer) CastVote(ctx context.Context, req *postsv1.CastVoteRequest) (*postsv1.CastVoteResponse, error) {
	userID, err := extractUserID(ctx)
	if err != nil {
		return nil, err
	}

	if req.GetPostId() == "" {
		return nil, status.Error(codes.InvalidArgument, "post_id is required")
	}

	post, err := s.postRepo.GetPost(ctx, req.GetPostId())
	if err != nil {
		if errors.Is(err, repository.ErrPostNotFound) {
			return nil, status.Error(codes.NotFound, "post not found")
		}
		s.logger.Error("get post for vote failed", zap.String("post_id", req.GetPostId()), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to get post")
	}
	if post.IsDeleted {
		return nil, status.Error(codes.NotFound, "post not found")
	}

	// Direction NONE = remove existing vote
	if req.GetDirection() == postsv1.VoteDirection_VOTE_DIRECTION_UNSPECIFIED {
		currentVote, err := s.voteRepo.GetVote(ctx, userID, post.ID)
		if errors.Is(err, repository.ErrVoteNotFound) || currentVote == nil {
			// No vote to remove — idempotent success
			return &postsv1.CastVoteResponse{Post: postToProto(post)}, nil
		}
		if err != nil {
			s.logger.Error("get vote for removal failed", zap.Error(err))
			return nil, status.Error(codes.Internal, "failed to get current vote")
		}

		// Estimate score after removal for hot_score computation
		scoreAdj := 0
		if currentVote.Direction == "up" {
			scoreAdj = -1
		} else if currentVote.Direction == "down" {
			scoreAdj = 1
		}
		newScore := post.Score + scoreAdj
		hotScore := computeHotScore(newScore, post.CreatedAt)

		if err := s.voteRepo.RemoveVote(ctx, userID, post.ID, hotScore); err != nil {
			s.logger.Error("remove vote failed", zap.String("post_id", post.ID), zap.Error(err))
			return nil, status.Error(codes.Internal, "failed to remove vote")
		}

		updatedPost, _ := s.postRepo.GetPost(ctx, post.ID)
		go s.producer.Produce(ctx, "votes.events", post.ID, map[string]any{
			"type":      "vote.cast",
			"post_id":   post.ID,
			"user_id":   userID,
			"direction": "none",
		})
		return &postsv1.CastVoteResponse{Post: postToProto(updatedPost)}, nil
	}

	direction := voteDirectionToString(req.GetDirection())

	// Estimate new score based on current vote state for hot_score computation.
	// The actual score is atomically recounted from the votes table in the TX.
	currentVote, _ := s.voteRepo.GetVote(ctx, userID, post.ID)
	newScore := post.Score
	if currentVote == nil {
		// New vote
		if direction == "up" {
			newScore++
		} else {
			newScore--
		}
	} else if currentVote.Direction != direction {
		// Direction change: up->down shifts score by -2, down->up by +2
		if direction == "up" {
			newScore += 2
		} else {
			newScore -= 2
		}
	}
	// Same direction = idempotent; score unchanged

	hotScore := computeHotScore(newScore, post.CreatedAt)

	if err := s.voteRepo.CastVote(ctx, userID, post.ID, direction, hotScore); err != nil {
		s.logger.Error("cast vote failed", zap.String("post_id", post.ID), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to cast vote")
	}

	updatedPost, _ := s.postRepo.GetPost(ctx, post.ID)
	go s.producer.Produce(ctx, "votes.events", post.ID, map[string]any{
		"type":      "vote.cast",
		"post_id":   post.ID,
		"user_id":   userID,
		"direction": direction,
	})

	return &postsv1.CastVoteResponse{Post: postToProto(updatedPost)}, nil
}

// GetVote returns the authenticated user's current vote on the given post.
// Returns VOTE_DIRECTION_UNSPECIFIED if the user has not voted.
func (s *VotesServer) GetVote(ctx context.Context, req *postsv1.GetVoteRequest) (*postsv1.GetVoteResponse, error) {
	userID, err := extractUserID(ctx)
	if err != nil {
		return nil, err
	}

	if req.GetPostId() == "" {
		return nil, status.Error(codes.InvalidArgument, "post_id is required")
	}

	vote, err := s.voteRepo.GetVote(ctx, userID, req.GetPostId())
	if errors.Is(err, repository.ErrVoteNotFound) {
		// No vote — return UNSPECIFIED (not an error)
		return &postsv1.GetVoteResponse{Direction: postsv1.VoteDirection_VOTE_DIRECTION_UNSPECIFIED}, nil
	}
	if err != nil {
		s.logger.Error("get vote failed", zap.String("post_id", req.GetPostId()), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to get vote")
	}

	return &postsv1.GetVoteResponse{Direction: voteDirectionFromString(vote.Direction)}, nil
}

// computeHotScore implements the Reddit hot ranking algorithm.
// score: net vote score (upvotes - downvotes)
// createdAt: post creation time (used for temporal decay)
func computeHotScore(score int, createdAt interface{ Unix() int64 }) float64 {
	const redditEpoch = int64(1134028003) // 2005-12-08T07:46:43Z
	epoch := createdAt.Unix() - redditEpoch

	s := math.Abs(float64(score))
	if s < 1 {
		s = 1
	}
	order := math.Log10(s)

	var sign float64
	switch {
	case score > 0:
		sign = 1
	case score < 0:
		sign = -1
	}

	raw := order + sign*float64(epoch)/45000
	return math.Round(raw*1e7) / 1e7
}

// voteDirectionToString converts a proto VoteDirection enum to the DB string value.
func voteDirectionToString(d postsv1.VoteDirection) string {
	if d == postsv1.VoteDirection_VOTE_DIRECTION_UP {
		return "up"
	}
	return "down"
}

// voteDirectionFromString converts a DB direction string to the proto enum value.
func voteDirectionFromString(d string) postsv1.VoteDirection {
	switch d {
	case "up":
		return postsv1.VoteDirection_VOTE_DIRECTION_UP
	case "down":
		return postsv1.VoteDirection_VOTE_DIRECTION_DOWN
	default:
		return postsv1.VoteDirection_VOTE_DIRECTION_UNSPECIFIED
	}
}
