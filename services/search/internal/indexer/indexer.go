package indexer

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/elastic/go-elasticsearch/v9"
	"go.uber.org/zap"
)

// Indexer performs Elasticsearch document write operations (upsert, update, delete).
// Uses plain net/http calls to avoid go-elasticsearch v9 TypedClient sending
// "compatible-with=9" headers that Elasticsearch 8.x rejects.
type Indexer struct {
	es      *elasticsearch.TypedClient // retained for API compatibility (future typed queries)
	esAddr  string
	http    *http.Client
	logger  *zap.Logger
}

// New creates a new Indexer with the provided Elasticsearch typed client.
func New(es *elasticsearch.TypedClient, logger *zap.Logger) *Indexer {
	esAddr := os.Getenv("ES_ADDR")
	if esAddr == "" {
		esAddr = "http://elasticsearch:9200"
	}
	return &Indexer{
		es:     es,
		esAddr: esAddr,
		http:   &http.Client{},
		logger: logger,
	}
}

// esRequest performs a JSON HTTP request to Elasticsearch.
// Uses plain application/json content-type (compatible with ES 8.x).
func (idx *Indexer) esRequest(ctx context.Context, method, path string, body []byte) (int, []byte, error) {
	url := idx.esAddr + path
	var bodyReader io.Reader
	if body != nil {
		bodyReader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return 0, nil, fmt.Errorf("building request %s %s: %w", method, path, err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")

	resp, err := idx.http.Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("executing request %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, respBody, nil
}

// UpsertPost indexes a post document (create or overwrite by ID).
func (idx *Indexer) UpsertPost(ctx context.Context, postID, communityID, authorID, title, body string) error {
	doc := map[string]any{
		"post_id":      postID,
		"title":        title,
		"body":         body,
		"community_id": communityID,
		"author_id":    authorID,
		"created_at":   time.Now().UTC().Format(time.RFC3339),
	}
	data, _ := json.Marshal(doc)
	status, respBody, err := idx.esRequest(ctx, http.MethodPut, "/posts/_doc/"+postID, data)
	if err != nil {
		return fmt.Errorf("ES index post %s: %w", postID, err)
	}
	if status != http.StatusOK && status != http.StatusCreated {
		return fmt.Errorf("ES index post %s: HTTP %d: %s", postID, status, respBody)
	}
	idx.logger.Debug("indexed post", zap.String("post_id", postID))
	return nil
}

// UpdatePost re-indexes a post with updated title and body.
func (idx *Indexer) UpdatePost(ctx context.Context, postID, title, body string) error {
	doc := map[string]any{
		"doc": map[string]any{
			"title": title,
			"body":  body,
		},
	}
	data, _ := json.Marshal(doc)
	status, respBody, err := idx.esRequest(ctx, http.MethodPost, "/posts/_update/"+postID, data)
	if err != nil {
		return fmt.Errorf("ES update post %s: %w", postID, err)
	}
	if status == http.StatusNotFound || strings.Contains(string(respBody), "not_found") {
		// If post was never indexed (e.g., created before search service existed), skip
		idx.logger.Warn("post not found for update, skipping", zap.String("post_id", postID))
		return nil
	}
	if status != http.StatusOK {
		return fmt.Errorf("ES update post %s: HTTP %d: %s", postID, status, respBody)
	}
	idx.logger.Debug("updated post", zap.String("post_id", postID))
	return nil
}

// DeletePost removes a post document from the index.
// Returns nil for 404 (desired state already satisfied).
func (idx *Indexer) DeletePost(ctx context.Context, postID string) error {
	status, respBody, err := idx.esRequest(ctx, http.MethodDelete, "/posts/_doc/"+postID, nil)
	if err != nil {
		return fmt.Errorf("ES delete post %s: %w", postID, err)
	}
	if status == http.StatusNotFound || strings.Contains(string(respBody), "not_found") {
		return nil // document already absent -- desired end state
	}
	if status != http.StatusOK {
		return fmt.Errorf("ES delete post %s: HTTP %d: %s", postID, status, respBody)
	}
	idx.logger.Debug("deleted post", zap.String("post_id", postID))
	return nil
}

// UpsertCommunity indexes a community document (create or overwrite by ID).
func (idx *Indexer) UpsertCommunity(ctx context.Context, communityID, name, slug, description string) error {
	doc := map[string]any{
		"community_id": communityID,
		"name":         name,
		"slug":         slug,
		"description":  description,
		"created_at":   time.Now().UTC().Format(time.RFC3339),
	}
	data, _ := json.Marshal(doc)
	status, respBody, err := idx.esRequest(ctx, http.MethodPut, "/communities/_doc/"+communityID, data)
	if err != nil {
		return fmt.Errorf("ES index community %s: %w", communityID, err)
	}
	if status != http.StatusOK && status != http.StatusCreated {
		return fmt.Errorf("ES index community %s: HTTP %d: %s", communityID, status, respBody)
	}
	idx.logger.Debug("indexed community", zap.String("community_id", communityID))
	return nil
}
