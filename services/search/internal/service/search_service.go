package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/elastic/go-elasticsearch/v9"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	searchv1 "github.com/dthoesen/reddit-clone/gen/go/search/v1"
)

// SearchServer implements the SearchService gRPC interface.
// Uses plain net/http for Elasticsearch queries to avoid go-elasticsearch v9
// TypedClient sending "compatible-with=9" headers that Elasticsearch 8.x rejects.
type SearchServer struct {
	searchv1.UnimplementedSearchServiceServer
	es       *elasticsearch.TypedClient // retained for API compatibility
	esAddr   string
	http     *http.Client
	logger   *zap.Logger
	validate *validator.Validate
}

// NewSearchServer creates a new SearchServer.
func NewSearchServer(es *elasticsearch.TypedClient, logger *zap.Logger) *SearchServer {
	esAddr := os.Getenv("ES_ADDR")
	if esAddr == "" {
		esAddr = "http://elasticsearch:9200"
	}
	return &SearchServer{
		es:       es,
		esAddr:   esAddr,
		http:     &http.Client{},
		logger:   logger,
		validate: validator.New(),
	}
}

// esSearch executes an Elasticsearch search query and returns the raw response body.
func (s *SearchServer) esSearch(ctx context.Context, index string, queryBytes []byte) (map[string]any, error) {
	url := s.esAddr + "/" + index + "/_search"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(queryBytes))
	if err != nil {
		return nil, fmt.Errorf("building ES search request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := s.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing ES search: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ES search returned HTTP %d: %s", resp.StatusCode, body)
	}

	var result map[string]any
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parsing ES response: %w", err)
	}
	return result, nil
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
	result, err := s.esSearch(ctx, "communities", queryBytes)
	if err != nil {
		s.logger.Error("ES autocomplete failed", zap.String("prefix", prefix), zap.Error(err))
		return nil, status.Error(codes.Internal, "autocomplete failed")
	}

	communities := extractCommunities(result)
	return &searchv1.AutocompleteResponse{Communities: communities}, nil
}

func (s *SearchServer) searchPosts(ctx context.Context, q, communityID string, from, size int) ([]*searchv1.PostResult, int64, error) {
	queryBytes := buildPostsQuery(q, communityID, from, size)
	result, err := s.esSearch(ctx, "posts", queryBytes)
	if err != nil {
		s.logger.Error("ES search posts failed", zap.String("query", q), zap.Error(err))
		return nil, 0, status.Error(codes.Internal, "search failed")
	}

	hits := extractHits(result)
	posts := make([]*searchv1.PostResult, 0, len(hits))
	for _, hit := range hits {
		source, ok := hit["_source"].(map[string]any)
		if !ok {
			continue
		}
		posts = append(posts, &searchv1.PostResult{
			PostId:      getString(source, "post_id"),
			Title:       getString(source, "title"),
			Body:        getString(source, "body"),
			CommunityId: getString(source, "community_id"),
			AuthorId:    getString(source, "author_id"),
		})
	}

	total := extractTotal(result)
	return posts, total, nil
}

func (s *SearchServer) searchCommunities(ctx context.Context, q string, from, size int) ([]*searchv1.CommunityResult, int64, error) {
	queryBytes := buildCommunitiesQuery(q, from, size)
	result, err := s.esSearch(ctx, "communities", queryBytes)
	if err != nil {
		s.logger.Error("ES search communities failed", zap.String("query", q), zap.Error(err))
		return nil, 0, status.Error(codes.Internal, "search failed")
	}

	communities := extractCommunities(result)
	total := extractTotal(result)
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

// extractHits returns the hits array from an ES search response.
func extractHits(result map[string]any) []map[string]any {
	hitsOuter, ok := result["hits"].(map[string]any)
	if !ok {
		return nil
	}
	hitsInner, ok := hitsOuter["hits"].([]any)
	if !ok {
		return nil
	}
	hits := make([]map[string]any, 0, len(hitsInner))
	for _, h := range hitsInner {
		if hit, ok := h.(map[string]any); ok {
			hits = append(hits, hit)
		}
	}
	return hits
}

// extractTotal returns the total hit count from an ES search response.
func extractTotal(result map[string]any) int64 {
	hitsOuter, ok := result["hits"].(map[string]any)
	if !ok {
		return 0
	}
	totalObj, ok := hitsOuter["total"].(map[string]any)
	if !ok {
		return 0
	}
	if v, ok := totalObj["value"].(float64); ok {
		return int64(v)
	}
	return 0
}

// extractCommunities extracts community results from an ES search response.
func extractCommunities(result map[string]any) []*searchv1.CommunityResult {
	hits := extractHits(result)
	communities := make([]*searchv1.CommunityResult, 0, len(hits))
	for _, hit := range hits {
		source, ok := hit["_source"].(map[string]any)
		if !ok {
			continue
		}
		communities = append(communities, &searchv1.CommunityResult{
			CommunityId: getString(source, "community_id"),
			Name:        getString(source, "name"),
			Description: getString(source, "description"),
			Slug:        getString(source, "slug"),
		})
	}
	return communities
}
