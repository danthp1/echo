package service

import (
	"context"

	postsv1 "github.com/dthoesen/reddit-clone/gen/go/posts/v1"
	"github.com/dthoesen/reddit-clone/services/posts/internal/events"
	"github.com/dthoesen/reddit-clone/services/posts/internal/repository"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// PostsServer implements the gRPC PostsServiceServer interface.
type PostsServer struct {
	postsv1.UnimplementedPostsServiceServer
	postRepo      repository.PostRepository
	communityRepo repository.CommunityRepository
	producer      *events.EventProducer
	logger        *zap.Logger
	validate      *validator.Validate
}

// NewPostsServer constructs a PostsServer with all dependencies injected.
func NewPostsServer(postRepo repository.PostRepository, communityRepo repository.CommunityRepository, producer *events.EventProducer, logger *zap.Logger) *PostsServer {
	return &PostsServer{
		postRepo:      postRepo,
		communityRepo: communityRepo,
		producer:      producer,
		logger:        logger,
		validate:      validator.New(),
	}
}

// createPostInput holds the validated fields for a CreatePost request.
type createPostInput struct {
	Title       string `validate:"required,max=300"`
	CommunityID string `validate:"required"`
}

// CreatePost creates a text or link post in a community.
// Requires X-User-ID header (T-03: authenticated write operation).
// T-03-05: membership check before INSERT prevents non-members from posting.
func (s *PostsServer) CreatePost(ctx context.Context, req *postsv1.CreatePostRequest) (*postsv1.CreatePostResponse, error) {
	userID, err := extractUserID(ctx)
	if err != nil {
		return nil, err
	}

	// POST-03: image posts are not yet implemented
	if req.GetPostType() == postsv1.PostType_POST_TYPE_IMAGE {
		return nil, status.Error(codes.Unimplemented, "image post upload is not available in this version")
	}

	inp := createPostInput{
		Title:       req.GetTitle(),
		CommunityID: req.GetCommunityId(),
	}
	if err := s.validate.Struct(inp); err != nil {
		s.logger.Warn("create post validation failed", zap.Error(err))
		return nil, status.Errorf(codes.InvalidArgument, "invalid input: %v", err)
	}

	// T-03-05: only community members may post
	isMember, err := s.communityRepo.IsMember(ctx, inp.CommunityID, userID)
	if err != nil {
		s.logger.Error("IsMember check failed",
			zap.String("community_id", inp.CommunityID),
			zap.String("user_id", userID),
			zap.Error(err),
		)
		return nil, status.Error(codes.Internal, "failed to check community membership")
	}
	if !isMember {
		return nil, status.Error(codes.PermissionDenied, "must be a community member to post")
	}

	// MOD-03: banned users cannot create posts (T-07-02)
	banned, err := s.communityRepo.IsBanned(ctx, inp.CommunityID, userID)
	if err != nil {
		s.logger.Error("IsBanned check failed",
			zap.String("community_id", inp.CommunityID),
			zap.String("user_id", userID),
			zap.Error(err),
		)
		return nil, status.Error(codes.Internal, "failed to check ban status")
	}
	if banned {
		return nil, status.Error(codes.PermissionDenied, "you are banned from this community")
	}

	// Map proto PostType enum to DB string value
	postTypeStr := "text"
	if req.GetPostType() == postsv1.PostType_POST_TYPE_LINK {
		postTypeStr = "link"
	}

	// Handle optional body and URL fields
	var body, url *string
	if b := req.GetBody(); b != "" {
		body = &b
	}
	if u := req.GetUrl(); u != "" {
		url = &u
	}

	post, err := s.postRepo.CreatePost(ctx, inp.CommunityID, userID, inp.Title, body, url, postTypeStr)
	if err != nil {
		s.logger.Error("create post failed",
			zap.String("community_id", inp.CommunityID),
			zap.String("author_id", userID),
			zap.Error(err),
		)
		return nil, status.Error(codes.Internal, "failed to create post")
	}

	// Publish event for downstream consumers (e.g., search indexer)
	bodyStr := ""
	if post.Body != nil {
		bodyStr = *post.Body
	}
	urlStr := ""
	if post.URL != nil {
		urlStr = *post.URL
	}
	s.producer.Produce(ctx, "posts.events", post.ID, map[string]any{
		"type":         "post.created",
		"post_id":      post.ID,
		"community_id": post.CommunityID,
		"author_id":    post.AuthorID,
		"title":        post.Title,
		"body":         bodyStr,
		"url":          urlStr,
		"post_type":    post.PostType,
	})

	s.logger.Info("post created",
		zap.String("post_id", post.ID),
		zap.String("author_id", userID),
		zap.String("community_id", inp.CommunityID),
	)

	return &postsv1.CreatePostResponse{
		Post: postToProto(post),
	}, nil
}

// GetPost retrieves a post by ID. Guest-accessible — no auth required.
// T-03-06: deleted post body is replaced with "[deleted]" — raw content never returned.
func (s *PostsServer) GetPost(ctx context.Context, req *postsv1.GetPostRequest) (*postsv1.GetPostResponse, error) {
	if req.GetPostId() == "" {
		return nil, status.Error(codes.InvalidArgument, "post_id is required")
	}

	post, err := s.postRepo.GetPost(ctx, req.GetPostId())
	if err != nil {
		if err == repository.ErrPostNotFound {
			return nil, status.Error(codes.NotFound, "post not found")
		}
		s.logger.Error("get post failed", zap.String("post_id", req.GetPostId()), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to get post")
	}

	protoPost := postToProto(post)

	// T-03-06: replace deleted content with "[deleted]" placeholder
	if post.IsDeleted {
		protoPost.Title = "[deleted]"
		protoPost.Body = "[deleted]"
		protoPost.Url = ""
	}

	return &postsv1.GetPostResponse{
		Post: protoPost,
		// UserVote defaults to VOTE_DIRECTION_UNSPECIFIED — full vote lookup in Plan 03
		UserVote: postsv1.VoteDirection_VOTE_DIRECTION_UNSPECIFIED,
	}, nil
}

// ListPosts returns a page of posts for a community sorted by HOT, NEW, or TOP.
// Uses keyset pagination — cursor is an opaque base64 token encoding the sort column + ID.
// T-03-08: limit clamped to 50 (denial-of-service mitigation).
func (s *PostsServer) ListPosts(ctx context.Context, req *postsv1.ListPostsRequest) (*postsv1.ListPostsResponse, error) {
	limit := int(req.GetLimit())
	if limit <= 0 || limit > 50 {
		limit = 25 // default page size
	}

	sort := sortOrderToString(req.GetSort())
	timeFilter := timeFilterToString(req.GetTimeFilter())

	cursorValue, cursorID, err := DecodeCursor(req.GetCursor())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid cursor")
	}

	// Fetch limit+1 to detect whether another page exists
	posts, err := s.postRepo.ListPosts(ctx, req.GetCommunityId(), sort, timeFilter, cursorValue, cursorID, limit+1)
	if err != nil {
		s.logger.Error("list posts failed", zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to list posts")
	}

	// Filter out removed posts — moderator-removed content should not appear in feeds
	filtered := make([]*repository.Post, 0, len(posts))
	for _, p := range posts {
		if !p.IsRemoved {
			filtered = append(filtered, p)
		}
	}
	posts = filtered

	// Sticky injection: on first page (no cursor), fetch and deduplicate the stickied post.
	// The actual prepend happens AFTER hasMore/limit truncation so the sticky does not
	// inflate the page beyond the requested limit (WR-03 fix).
	var stickyPost *repository.Post
	if cursorValue == "" {
		if sp, err := s.postRepo.GetStickyPost(ctx, req.GetCommunityId()); err == nil && sp != nil {
			stickyPost = sp
			deduped := make([]*repository.Post, 0, len(posts))
			for _, p := range posts {
				if p.ID != sp.ID {
					deduped = append(deduped, p)
				}
			}
			posts = deduped
		}
		// If GetStickyPost returns an error (e.g., no sticky), that is fine — continue without sticky
	}

	hasMore := len(posts) > limit
	if hasMore {
		posts = posts[:limit]
	}

	// Prepend sticky after truncation so total count remains ≤ limit+1 only when sticky exists
	if stickyPost != nil {
		posts = append([]*repository.Post{stickyPost}, posts...)
	}

	var nextCursor string
	if hasMore && len(posts) > 0 {
		last := posts[len(posts)-1]
		switch sort {
		case "hot":
			nextCursor = EncodeHotCursor(last.HotScore, last.ID)
		case "new":
			nextCursor = EncodeNewCursor(last.CreatedAt, last.ID)
		case "top":
			nextCursor = EncodeTopCursor(last.Score, last.ID)
		}
	}

	return &postsv1.ListPostsResponse{
		Posts:      postsToProto(posts),
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}, nil
}

// sortOrderToString converts a proto SortOrder enum to the repository string value.
func sortOrderToString(s postsv1.SortOrder) string {
	switch s {
	case postsv1.SortOrder_SORT_ORDER_NEW:
		return "new"
	case postsv1.SortOrder_SORT_ORDER_TOP:
		return "top"
	default:
		return "hot"
	}
}

// timeFilterToString converts a proto TimeFilter enum to the repository string value.
func timeFilterToString(f postsv1.TimeFilter) string {
	switch f {
	case postsv1.TimeFilter_TIME_FILTER_DAY:
		return "day"
	case postsv1.TimeFilter_TIME_FILTER_WEEK:
		return "week"
	case postsv1.TimeFilter_TIME_FILTER_MONTH:
		return "month"
	case postsv1.TimeFilter_TIME_FILTER_YEAR:
		return "year"
	default:
		return "all"
	}
}

// postsToProto converts a slice of repository Posts to proto Post messages.
func postsToProto(posts []*repository.Post) []*postsv1.Post {
	result := make([]*postsv1.Post, len(posts))
	for i, p := range posts {
		result[i] = postToProto(p)
	}
	return result
}

// UpdatePost updates the title and body of a post owned by the authenticated user.
// Requires X-User-ID header.
// T-03-04: author check (post.AuthorID == userID) prevents unauthorized edits.
func (s *PostsServer) UpdatePost(ctx context.Context, req *postsv1.UpdatePostRequest) (*postsv1.UpdatePostResponse, error) {
	userID, err := extractUserID(ctx)
	if err != nil {
		return nil, err
	}

	if req.GetPostId() == "" {
		return nil, status.Error(codes.InvalidArgument, "post_id is required")
	}

	// Fetch post to check authorship and deletion status
	existing, err := s.postRepo.GetPost(ctx, req.GetPostId())
	if err != nil {
		if err == repository.ErrPostNotFound {
			return nil, status.Error(codes.NotFound, "post not found")
		}
		s.logger.Error("get post for update failed", zap.String("post_id", req.GetPostId()), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to get post")
	}

	// T-03-04: only the author can edit
	if existing.AuthorID != userID {
		return nil, status.Error(codes.PermissionDenied, "only the author can edit this post")
	}

	// Deleted posts cannot be edited
	if existing.IsDeleted {
		return nil, status.Error(codes.NotFound, "post not found")
	}

	var body *string
	if b := req.GetBody(); b != "" {
		body = &b
	}

	updated, err := s.postRepo.UpdatePost(ctx, req.GetPostId(), req.GetTitle(), body)
	if err != nil {
		if err == repository.ErrPostNotFound {
			return nil, status.Error(codes.NotFound, "post not found")
		}
		s.logger.Error("update post failed", zap.String("post_id", req.GetPostId()), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to update post")
	}

	updatedBody := ""
	if updated.Body != nil {
		updatedBody = *updated.Body
	}
	s.producer.Produce(ctx, "posts.events", updated.ID, map[string]any{
		"type":    "post.updated",
		"post_id": updated.ID,
		"title":   updated.Title,
		"body":    updatedBody,
	})

	return &postsv1.UpdatePostResponse{
		Post: postToProto(updated),
	}, nil
}

// DeletePost soft-deletes a post owned by the authenticated user.
// Requires X-User-ID header.
// T-03-04: author check prevents unauthorized deletions.
func (s *PostsServer) DeletePost(ctx context.Context, req *postsv1.DeletePostRequest) (*postsv1.DeletePostResponse, error) {
	userID, err := extractUserID(ctx)
	if err != nil {
		return nil, err
	}

	if req.GetPostId() == "" {
		return nil, status.Error(codes.InvalidArgument, "post_id is required")
	}

	// Fetch post to check authorship
	existing, err := s.postRepo.GetPost(ctx, req.GetPostId())
	if err != nil {
		if err == repository.ErrPostNotFound {
			return nil, status.Error(codes.NotFound, "post not found")
		}
		s.logger.Error("get post for delete failed", zap.String("post_id", req.GetPostId()), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to get post")
	}

	// T-03-04: only the author can delete
	if existing.AuthorID != userID {
		return nil, status.Error(codes.PermissionDenied, "only the author can delete this post")
	}

	if err := s.postRepo.DeletePost(ctx, req.GetPostId()); err != nil {
		s.logger.Error("delete post failed", zap.String("post_id", req.GetPostId()), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to delete post")
	}

	s.producer.Produce(ctx, "posts.events", req.GetPostId(), map[string]any{
		"type":    "post.deleted",
		"post_id": req.GetPostId(),
	})

	return &postsv1.DeletePostResponse{}, nil
}

// postToProto converts a repository Post to the proto Post message.
func postToProto(p *repository.Post) *postsv1.Post {
	proto := &postsv1.Post{
		Id:          p.ID,
		CommunityId: p.CommunityID,
		AuthorId:    p.AuthorID,
		Title:       p.Title,
		Upvotes:     int32(p.Upvotes),
		Downvotes:   int32(p.Downvotes),
		Score:       int32(p.Score),
		HotScore:    float32(p.HotScore),
		IsDeleted:   p.IsDeleted,
		CreatedAt:   timestamppb.New(p.CreatedAt),
	}

	if p.Body != nil {
		proto.Body = *p.Body
	}
	if p.URL != nil {
		proto.Url = *p.URL
	}
	if p.EditedAt != nil {
		proto.EditedAt = timestamppb.New(*p.EditedAt)
	}

	// Map DB post_type string to proto PostType enum
	switch p.PostType {
	case "text":
		proto.PostType = postsv1.PostType_POST_TYPE_TEXT
	case "link":
		proto.PostType = postsv1.PostType_POST_TYPE_LINK
	case "image":
		proto.PostType = postsv1.PostType_POST_TYPE_IMAGE
	default:
		proto.PostType = postsv1.PostType_POST_TYPE_UNSPECIFIED
	}

	// Map moderation and media fields (T-07-04: [removed] masking)
	proto.IsRemoved = p.IsRemoved
	proto.IsStickied = p.IsStickied
	if p.ImageURL != nil {
		proto.ImageUrl = *p.ImageURL
	}
	if p.OGTitle != nil {
		proto.OgTitle = *p.OGTitle
	}
	if p.OGImage != nil {
		proto.OgImage = *p.OGImage
	}

	// T-07-04: moderator-removed posts hide content from API consumers
	if p.IsRemoved {
		proto.Title = "[removed]"
		proto.Body = ""
		proto.Url = ""
	}

	return proto
}
