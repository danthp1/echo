package service

import (
	"context"
	"errors"

	commentsv1 "github.com/dthoesen/reddit-clone/gen/go/comments/v1"
	postsv1 "github.com/dthoesen/reddit-clone/gen/go/posts/v1"
	"github.com/dthoesen/reddit-clone/services/posts/internal/repository"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// RemovePost marks a post as removed by a moderator.
// T-07-01: only moderators of the post's community may remove posts.
func (s *PostsServer) RemovePost(ctx context.Context, req *postsv1.RemovePostRequest) (*postsv1.RemovePostResponse, error) {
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
		s.logger.Error("get post for remove failed", zap.String("post_id", req.GetPostId()), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to get post")
	}

	isMod, err := s.communityRepo.IsModerator(ctx, post.CommunityID, userID)
	if err != nil {
		s.logger.Error("IsModerator check failed",
			zap.String("community_id", post.CommunityID),
			zap.String("user_id", userID),
			zap.Error(err),
		)
		return nil, status.Error(codes.Internal, "failed to check moderator status")
	}
	if !isMod {
		return nil, status.Error(codes.PermissionDenied, "only moderators can remove posts")
	}

	if err := s.postRepo.RemovePost(ctx, req.GetPostId(), userID); err != nil {
		s.logger.Error("remove post failed", zap.String("post_id", req.GetPostId()), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to remove post")
	}

	return &postsv1.RemovePostResponse{}, nil
}

// StickyPost sets or clears the sticky flag for a post in a community.
// T-07-01: only moderators of the post's community may sticky posts.
func (s *PostsServer) StickyPost(ctx context.Context, req *postsv1.StickyPostRequest) (*postsv1.StickyPostResponse, error) {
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
		s.logger.Error("get post for sticky failed", zap.String("post_id", req.GetPostId()), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to get post")
	}

	isMod, err := s.communityRepo.IsModerator(ctx, post.CommunityID, userID)
	if err != nil {
		s.logger.Error("IsModerator check failed",
			zap.String("community_id", post.CommunityID),
			zap.String("user_id", userID),
			zap.Error(err),
		)
		return nil, status.Error(codes.Internal, "failed to check moderator status")
	}
	if !isMod {
		return nil, status.Error(codes.PermissionDenied, "only moderators can sticky posts")
	}

	updated, err := s.postRepo.StickyPost(ctx, post.CommunityID, req.GetPostId(), req.GetSticky())
	if err != nil {
		s.logger.Error("sticky post failed", zap.String("post_id", req.GetPostId()), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to update sticky status")
	}

	return &postsv1.StickyPostResponse{Post: postToProto(updated)}, nil
}

// RemoveComment marks a comment as removed by a moderator.
// T-07-01: only moderators of the comment's community may remove comments.
func (s *CommentsServer) RemoveComment(ctx context.Context, req *commentsv1.RemoveCommentRequest) (*commentsv1.RemoveCommentResponse, error) {
	userID, err := extractUserID(ctx)
	if err != nil {
		return nil, err
	}

	if req.GetCommentId() == "" {
		return nil, status.Error(codes.InvalidArgument, "comment_id is required")
	}

	comment, err := s.commentRepo.GetComment(ctx, req.GetCommentId())
	if err != nil {
		if errors.Is(err, repository.ErrCommentNotFound) {
			return nil, status.Error(codes.NotFound, "comment not found")
		}
		s.logger.Error("get comment for remove failed", zap.String("comment_id", req.GetCommentId()), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to get comment")
	}

	post, err := s.postRepo.GetPost(ctx, comment.PostID)
	if err != nil {
		if errors.Is(err, repository.ErrPostNotFound) {
			return nil, status.Error(codes.NotFound, "post not found")
		}
		s.logger.Error("get post for comment remove failed", zap.String("post_id", comment.PostID), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to get post")
	}

	isMod, err := s.communityRepo.IsModerator(ctx, post.CommunityID, userID)
	if err != nil {
		s.logger.Error("IsModerator check failed",
			zap.String("community_id", post.CommunityID),
			zap.String("user_id", userID),
			zap.Error(err),
		)
		return nil, status.Error(codes.Internal, "failed to check moderator status")
	}
	if !isMod {
		return nil, status.Error(codes.PermissionDenied, "only moderators can remove comments")
	}

	if err := s.commentRepo.RemoveComment(ctx, req.GetCommentId(), userID); err != nil {
		s.logger.Error("remove comment failed", zap.String("comment_id", req.GetCommentId()), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to remove comment")
	}

	return &commentsv1.RemoveCommentResponse{}, nil
}
