package consumer_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/segmentio/kafka-go"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/dthoesen/reddit-clone/services/search/internal/consumer"
)

// mockIndexer implements IndexerInterface for testing.
type mockIndexer struct {
	mock.Mock
}

func (m *mockIndexer) UpsertPost(ctx context.Context, postID, communityID, authorID, title, body string) error {
	args := m.Called(ctx, postID, communityID, authorID, title, body)
	return args.Error(0)
}

func (m *mockIndexer) UpdatePost(ctx context.Context, postID, title, body string) error {
	args := m.Called(ctx, postID, title, body)
	return args.Error(0)
}

func (m *mockIndexer) DeletePost(ctx context.Context, postID string) error {
	args := m.Called(ctx, postID)
	return args.Error(0)
}

func (m *mockIndexer) UpsertCommunity(ctx context.Context, communityID, name, slug, description string) error {
	args := m.Called(ctx, communityID, name, slug, description)
	return args.Error(0)
}

func newTestConsumer(idx *mockIndexer) *consumer.Consumer {
	return consumer.NewConsumer([]string{"localhost:9092"}, idx, zap.NewNop())
}

func mustMarshal(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	require.NoError(t, err)
	return b
}

// TestProcessMessagePostCreated verifies UpsertPost is called with correct args.
func TestProcessMessagePostCreated(t *testing.T) {
	idx := new(mockIndexer)
	c := newTestConsumer(idx)

	payload := map[string]any{
		"type":         "post.created",
		"post_id":      "post-123",
		"community_id": "comm-456",
		"author_id":    "user-789",
		"title":        "Hello World",
		"body":         "Some body text",
	}

	idx.On("UpsertPost", mock.Anything, "post-123", "comm-456", "user-789", "Hello World", "Some body text").
		Return(nil)

	msg := kafka.Message{Value: mustMarshal(t, payload)}
	err := c.ProcessMessageExported(context.Background(), msg)

	require.NoError(t, err)
	idx.AssertCalled(t, "UpsertPost", mock.Anything, "post-123", "comm-456", "user-789", "Hello World", "Some body text")
	idx.AssertExpectations(t)
}

// TestProcessMessagePostUpdated verifies UpdatePost is called with correct args.
func TestProcessMessagePostUpdated(t *testing.T) {
	idx := new(mockIndexer)
	c := newTestConsumer(idx)

	payload := map[string]any{
		"type":    "post.updated",
		"post_id": "post-abc",
		"title":   "Updated Title",
		"body":    "Updated body",
	}

	idx.On("UpdatePost", mock.Anything, "post-abc", "Updated Title", "Updated body").
		Return(nil)

	msg := kafka.Message{Value: mustMarshal(t, payload)}
	err := c.ProcessMessageExported(context.Background(), msg)

	require.NoError(t, err)
	idx.AssertCalled(t, "UpdatePost", mock.Anything, "post-abc", "Updated Title", "Updated body")
	idx.AssertExpectations(t)
}

// TestProcessMessagePostDeleted verifies DeletePost is called with correct post_id.
func TestProcessMessagePostDeleted(t *testing.T) {
	idx := new(mockIndexer)
	c := newTestConsumer(idx)

	payload := map[string]any{
		"type":    "post.deleted",
		"post_id": "post-del-1",
	}

	idx.On("DeletePost", mock.Anything, "post-del-1").Return(nil)

	msg := kafka.Message{Value: mustMarshal(t, payload)}
	err := c.ProcessMessageExported(context.Background(), msg)

	require.NoError(t, err)
	idx.AssertCalled(t, "DeletePost", mock.Anything, "post-del-1")
	idx.AssertExpectations(t)
}

// TestProcessMessageCommunityCreated verifies UpsertCommunity is called correctly.
func TestProcessMessageCommunityCreated(t *testing.T) {
	idx := new(mockIndexer)
	c := newTestConsumer(idx)

	payload := map[string]any{
		"type":         "community.created",
		"community_id": "comm-101",
		"name":         "golang",
		"slug":         "golang",
		"creator_id":   "user-999",
		"description":  "Go programming language",
	}

	idx.On("UpsertCommunity", mock.Anything, "comm-101", "golang", "golang", "Go programming language").
		Return(nil)

	msg := kafka.Message{Value: mustMarshal(t, payload)}
	err := c.ProcessMessageExported(context.Background(), msg)

	require.NoError(t, err)
	idx.AssertCalled(t, "UpsertCommunity", mock.Anything, "comm-101", "golang", "golang", "Go programming language")
	idx.AssertExpectations(t)
}

// TestProcessMessageUnknownType verifies unknown event types return nil without calling indexer.
func TestProcessMessageUnknownType(t *testing.T) {
	idx := new(mockIndexer)
	c := newTestConsumer(idx)

	payload := map[string]any{
		"type": "vote.cast",
		"data": "something",
	}

	msg := kafka.Message{Value: mustMarshal(t, payload)}
	err := c.ProcessMessageExported(context.Background(), msg)

	require.NoError(t, err)
	// No indexer methods should have been called
	idx.AssertNotCalled(t, "UpsertPost")
	idx.AssertNotCalled(t, "UpdatePost")
	idx.AssertNotCalled(t, "DeletePost")
	idx.AssertNotCalled(t, "UpsertCommunity")
}

// TestProcessMessageMalformedJSON verifies malformed JSON returns nil without calling indexer.
func TestProcessMessageMalformedJSON(t *testing.T) {
	idx := new(mockIndexer)
	c := newTestConsumer(idx)

	msg := kafka.Message{Value: []byte("{not valid json")}
	err := c.ProcessMessageExported(context.Background(), msg)

	require.NoError(t, err)
	idx.AssertNotCalled(t, "UpsertPost")
	idx.AssertNotCalled(t, "UpdatePost")
	idx.AssertNotCalled(t, "DeletePost")
	idx.AssertNotCalled(t, "UpsertCommunity")
}
