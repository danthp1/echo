package service

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/elastic/go-elasticsearch/v9"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	searchv1 "github.com/dthoesen/reddit-clone/gen/go/search/v1"
)

// SearchServer implements the SearchService gRPC interface.
type SearchServer struct {
	searchv1.UnimplementedSearchServiceServer
	es       *elasticsearch.TypedClient
	logger   *zap.Logger
	validate *validator.Validate
}

// NewSearchServer creates a new SearchServer.
func NewSearchServer(es *elasticsearch.TypedClient, logger *zap.Logger) *SearchServer {
	return &SearchServer{
		es:       es,
		logger:   logger,
		validate: validator.New(),
	}
}

type searchInput struct {
	Query string `validate:"required,max=200"`
}

// Search handles full-text search for posts and communities (SRCH-01, SRCH-02, SRCH-03).
func (s *SearchServer) Search(ctx context.Context, req *searchv1.SearchRequest) (*searchv1.SearchResponse, error) {
	// Input validation
	if err := s.validate.Struct(searchInput{Query: req.GetQuery()}); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid input: %v", err)
	}

	// Clamp size to prevent resource exhaustion
	size := int(req.GetSize())
	if size <= 0 || size > 50 {
		size = 10
	}
	page := int(req.GetPage())
	if page <= 0 {
		page = 1
	}
	from := (page - 1) * size

	searchType := req.GetType()
	if searchType == "" {
		searchType = "posts" // default to posts search
	}

	resp := &searchv1.SearchResponse{}

	switch searchType {
	case "posts":
		posts, total, err := s.searchPosts(ctx, req.GetQuery(), req.GetCommunityId(), from, size)
		if err != nil {
			return nil, err
		}
		resp.Posts = posts
		resp.Total = total
	case "communities":
		communities, total, err := s.searchCommunities(ctx, req.GetQuery(), from, size)
		if err != nil {
			return nil, err
		}
		resp.Communities = communities
		resp.Total = total
	default:
		return nil, status.Errorf(codes.InvalidArgument, "type must be 'posts' or 'communities'")
	}

	return resp, nil
}

// Autocomplete returns prefix-matched community names (SRCH-05).
func (s *SearchServer) Autocomplete(ctx context.Context, req *searchv1.AutocompleteRequest) (*searchv1.AutocompleteResponse, error) {
	prefix := req.GetPrefix()
	if prefix == "" {
		return &searchv1.AutocompleteResponse{}, nil
	}
	if len(prefix) > 100 {
		prefix = prefix[:100]
	}

	queryBytes := buildAutocompleteQuery(prefix)
	res, err := s.es.Search().Index("communities").Raw(bytes.NewReader(queryBytes)).Do(ctx)
	if err != nil {
		s.logger.Error("ES autocomplete failed", zap.String("prefix", prefix), zap.Error(err))
		return nil, status.Error(codes.Internal, "autocomplete failed")
	}

	communities := make([]*searchv1.CommunityResult, 0, len(res.Hits.Hits))
	for _, hit := range res.Hits.Hits {
		var doc map[string]any
		if err := json.Unmarshal(hit.Source_, &doc); err != nil {
			continue
		}
		communities = append(communities, &searchv1.CommunityResult{
			CommunityId: getString(doc, "community_id"),
			Name:        getString(doc, "name"),
			Slug:        getString(doc, "slug"),
		})
	}

	return &searchv1.AutocompleteResponse{Communities: communities}, nil
}

func (s *SearchServer) searchPosts(ctx context.Context, q, communityID string, from, size int) ([]*searchv1.PostResult, int64, error) {
	queryBytes := buildPostsQuery(q, communityID, from, size)
	res, err := s.es.Search().Index("posts").Raw(bytes.NewReader(queryBytes)).Do(ctx)
	if err != nil {
		s.logger.Error("ES search posts failed", zap.String("query", q), zap.Error(err))
		return nil, 0, status.Error(codes.Internal, "search failed")
	}

	posts := make([]*searchv1.PostResult, 0, len(res.Hits.Hits))
	for _, hit := range res.Hits.Hits {
		var doc map[string]any
		if err := json.Unmarshal(hit.Source_, &doc); err != nil {
			continue
		}
		posts = append(posts, &searchv1.PostResult{
			PostId:      getString(doc, "post_id"),
			Title:       getString(doc, "title"),
			Body:        getString(doc, "body"),
			CommunityId: getString(doc, "community_id"),
			AuthorId:    getString(doc, "author_id"),
		})
	}

	total := res.Hits.Total.Value
	return posts, total, nil
}

func (s *SearchServer) searchCommunities(ctx context.Context, q string, from, size int) ([]*searchv1.CommunityResult, int64, error) {
	queryBytes := buildCommunitiesQuery(q, from, size)
	res, err := s.es.Search().Index("communities").Raw(bytes.NewReader(queryBytes)).Do(ctx)
	if err != nil {
		s.logger.Error("ES search communities failed", zap.String("query", q), zap.Error(err))
		return nil, 0, status.Error(codes.Internal, "search failed")
	}

	communities := make([]*searchv1.CommunityResult, 0, len(res.Hits.Hits))
	for _, hit := range res.Hits.Hits {
		var doc map[string]any
		if err := json.Unmarshal(hit.Source_, &doc); err != nil {
			continue
		}
		communities = append(communities, &searchv1.CommunityResult{
			CommunityId: getString(doc, "community_id"),
			Name:        getString(doc, "name"),
			Description: getString(doc, "description"),
			Slug:        getString(doc, "slug"),
		})
	}

	total := res.Hits.Total.Value
	return communities, total, nil
}

// Query builders

func buildPostsQuery(q, communityID string, from, size int) []byte {
	must := map[string]any{
		"multi_match": map[string]any{
			"query":  q,
			"fields": []string{"title", "body"},
			"type":   "best_fields",
		},
	}
	boolQ := map[string]any{"must": must}
	if communityID != "" {
		boolQ["filter"] = map[string]any{
			"term": map[string]any{"community_id": communityID},
		}
	}
	query := map[string]any{
		"query": map[string]any{"bool": boolQ},
		"from":  from,
		"size":  size,
	}
	b, _ := json.Marshal(query)
	return b
}

func buildCommunitiesQuery(q string, from, size int) []byte {
	query := map[string]any{
		"query": map[string]any{
			"multi_match": map[string]any{
				"query":  q,
				"fields": []string{"name", "description"},
				"type":   "best_fields",
			},
		},
		"from": from,
		"size": size,
	}
	b, _ := json.Marshal(query)
	return b
}

func buildAutocompleteQuery(prefix string) []byte {
	query := map[string]any{
		"query": map[string]any{
			"multi_match": map[string]any{
				"query":  prefix,
				"type":   "bool_prefix",
				"fields": []string{"name", "name._2gram", "name._3gram"},
			},
		},
		"size":    10,
		"_source": []string{"community_id", "name", "slug"},
	}
	b, _ := json.Marshal(query)
	return b
}

// Helper to safely extract string from map
func getString(m map[string]any, key string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}
