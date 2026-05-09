package indexer_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"

	"github.com/dthoesen/reddit-clone/services/search/internal/indexer"
)

// TestNewIndexer verifies the Indexer constructor returns a non-nil instance.
// Full integration tests (UpsertPost, UpdatePost, DeletePost, UpsertCommunity)
// require a running Elasticsearch instance and are deferred to integration test phase.
func TestNewIndexer(t *testing.T) {
	logger := zap.NewNop()
	// Pass nil ES client -- unit test only verifies constructor does not panic
	idx := indexer.New(nil, logger)
	assert.NotNil(t, idx)
}
