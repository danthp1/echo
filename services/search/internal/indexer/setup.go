package indexer

import (
	"bytes"
	"context"
	"fmt"

	"github.com/elastic/go-elasticsearch/v9"
	"go.uber.org/zap"
)

const postsIndexMapping = `{
  "settings": {
    "number_of_shards": 1,
    "number_of_replicas": 0
  },
  "mappings": {
    "dynamic": false,
    "properties": {
      "post_id":      { "type": "keyword" },
      "title":        { "type": "search_as_you_type" },
      "body":         { "type": "text" },
      "community_id": { "type": "keyword" },
      "author_id":    { "type": "keyword" },
      "created_at":   { "type": "date" }
    }
  }
}`

const communitiesIndexMapping = `{
  "settings": {
    "number_of_shards": 1,
    "number_of_replicas": 0
  },
  "mappings": {
    "dynamic": false,
    "properties": {
      "community_id": { "type": "keyword" },
      "name":         { "type": "search_as_you_type" },
      "description":  { "type": "text" },
      "slug":         { "type": "keyword" },
      "created_at":   { "type": "date" }
    }
  }
}`

// EnsureIndices creates the posts and communities Elasticsearch indices if they
// do not already exist. MUST be called before the Kafka consumer goroutine starts
// to prevent dynamic mapping from auto-creating indices with wrong field types.
// Safe to call on every restart (idempotent).
func EnsureIndices(ctx context.Context, es *elasticsearch.TypedClient, logger *zap.Logger) error {
	for _, idx := range []struct {
		name    string
		mapping string
	}{
		{"posts", postsIndexMapping},
		{"communities", communitiesIndexMapping},
	} {
		exists, err := es.Indices.Exists(idx.name).Do(ctx)
		if err != nil {
			return fmt.Errorf("checking index %s: %w", idx.name, err)
		}
		if exists {
			logger.Info("elasticsearch index already exists", zap.String("index", idx.name))
			continue
		}
		_, err = es.Indices.Create(idx.name).Raw(bytes.NewBufferString(idx.mapping)).Do(ctx)
		if err != nil {
			return fmt.Errorf("creating index %s: %w", idx.name, err)
		}
		logger.Info("elasticsearch index created", zap.String("index", idx.name))
	}
	return nil
}
