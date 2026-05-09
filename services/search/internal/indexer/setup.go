package indexer

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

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
//
// NOTE: Uses plain net/http instead of the TypedClient API because the
// go-elasticsearch v9 TypedClient hardcodes "compatible-with=9" headers which
// Elasticsearch 8.x rejects (it only accepts compatible-with=7 or compatible-with=8).
// Plain "application/json" content-type is accepted by all ES 8.x versions.
// The es parameter is kept for future use (e.g., index template management).
func EnsureIndices(ctx context.Context, es *elasticsearch.TypedClient, logger *zap.Logger) error {
	// Resolve the ES base URL from environment (same source as config.Load())
	esAddr := os.Getenv("ES_ADDR")
	if esAddr == "" {
		esAddr = "http://elasticsearch:9200" // Docker Compose service name default
	}

	httpClient := &http.Client{}

	for _, idx := range []struct {
		name    string
		mapping string
	}{
		{"posts", postsIndexMapping},
		{"communities", communitiesIndexMapping},
	} {
		// Check existence: GET /<index> returns 200 if exists, 404 if not
		checkURL := esAddr + "/" + idx.name
		checkReq, err := http.NewRequestWithContext(ctx, http.MethodGet, checkURL, nil)
		if err != nil {
			return fmt.Errorf("building existence check request for %s: %w", idx.name, err)
		}
		checkReq.Header.Set("Accept", "application/json")

		checkResp, err := httpClient.Do(checkReq)
		if err != nil {
			return fmt.Errorf("checking index %s existence: %w", idx.name, err)
		}
		checkResp.Body.Close()

		if checkResp.StatusCode == http.StatusOK {
			logger.Info("elasticsearch index already exists", zap.String("index", idx.name))
			continue
		}

		// Create the index with the mapping
		createURL := esAddr + "/" + idx.name
		createReq, err := http.NewRequestWithContext(ctx, http.MethodPut, createURL,
			bytes.NewBufferString(idx.mapping))
		if err != nil {
			return fmt.Errorf("building create request for %s: %w", idx.name, err)
		}
		createReq.Header.Set("Content-Type", "application/json")
		createReq.Header.Set("Accept", "application/json")

		createResp, err := httpClient.Do(createReq)
		if err != nil {
			return fmt.Errorf("creating index %s: %w", idx.name, err)
		}
		body, _ := io.ReadAll(createResp.Body)
		createResp.Body.Close()

		if createResp.StatusCode != http.StatusOK {
			// resource_already_exists_exception = another instance beat us to it (harmless race)
			if strings.Contains(string(body), "resource_already_exists_exception") {
				logger.Info("elasticsearch index already exists (concurrent create)",
					zap.String("index", idx.name))
				continue
			}
			return fmt.Errorf("creating index %s: HTTP %d: %s", idx.name, createResp.StatusCode, body)
		}
		logger.Info("elasticsearch index created", zap.String("index", idx.name))
	}
	return nil
}
