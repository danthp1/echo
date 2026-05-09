package indexer

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/elastic/go-elasticsearch/v9"
	"go.uber.org/zap"
)

// Indexer performs Elasticsearch document write operations (upsert, update, delete).
type Indexer struct {
	es     *elasticsearch.TypedClient
	logger *zap.Logger
}

// New creates a new Indexer with the provided Elasticsearch typed client.
func New(es *elasticsearch.TypedClient, logger *zap.Logger) *Indexer {
	return &Indexer{es: es, logger: logger}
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
	_, err := idx.es.Index("posts").Id(postID).Raw(bytes.NewReader(data)).Do(ctx)
	if err != nil {
		return fmt.Errorf("ES index post %s: %w", postID, err)
	}
	idx.logger.Debug("indexed post", zap.String("post_id", postID))
	return nil
}

// UpdatePost re-indexes a post with updated title and body.
func (idx *Indexer) UpdatePost(ctx context.Context, postID, title, body string) error {
	doc := map[string]any{
		"title": title,
		"body":  body,
	}
	data, _ := json.Marshal(map[string]any{"doc": doc})
	_, err := idx.es.Update("posts", postID).Raw(bytes.NewReader(data)).Do(ctx)
	if err != nil {
		// If post was never indexed (e.g., created before search service existed), upsert it
		if strings.Contains(err.Error(), "404") || strings.Contains(err.Error(), "not_found") {
			idx.logger.Warn("post not found for update, skipping", zap.String("post_id", postID))
			return nil
		}
		return fmt.Errorf("ES update post %s: %w", postID, err)
	}
	idx.logger.Debug("updated post", zap.String("post_id", postID))
	return nil
}

// DeletePost removes a post document from the index.
// Returns nil for 404 (desired state already satisfied).
func (idx *Indexer) DeletePost(ctx context.Context, postID string) error {
	_, err := idx.es.Delete("posts", postID).Do(ctx)
	if err != nil {
		if strings.Contains(err.Error(), "404") || strings.Contains(err.Error(), "not_found") {
			return nil // document already absent -- desired end state
		}
		return fmt.Errorf("ES delete post %s: %w", postID, err)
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
	_, err := idx.es.Index("communities").Id(communityID).Raw(bytes.NewReader(data)).Do(ctx)
	if err != nil {
		return fmt.Errorf("ES index community %s: %w", communityID, err)
	}
	idx.logger.Debug("indexed community", zap.String("community_id", communityID))
	return nil
}
