package consumer

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	goredis "github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

// ─── Mock NotifRepoInterface ──────────────────────────────────────────────────

type mockNotifRepo struct {
	mock.Mock
}

func (m *mockNotifRepo) CreateNotification(ctx context.Context, userID, actorID, notifType, referenceID, referenceType string) error {
	args := m.Called(ctx, userID, actorID, notifType, referenceID, referenceType)
	return args.Error(0)
}

// ─── Helper: unreachable Redis (fire-and-forget, failures are logged as WARN) ──

func noopRedis() *goredis.Client {
	return goredis.NewClient(&goredis.Options{Addr: "localhost:59999"})
}

// ─── Helper: build a kafka.Message from a struct ──────────────────────────────

func kafkaMsg(v interface{}) kafka.Message {
	b, _ := json.Marshal(v)
	return kafka.Message{Value: b}
}

// ─── Tests for processCommentCreated ─────────────────────────────────────────

func TestProcessCommentCreated_PostReply(t *testing.T) {
	repo := &mockNotifRepo{}
	repo.On("CreateNotification",
		mock.Anything,
		"post-author", "commenter", "post_reply", "comment-1", "comment",
	).Return(nil)

	c := NewConsumer([]string{"localhost:59999"}, repo, noopRedis(), zap.NewNop())

	msg := kafkaMsg(commentCreatedEvent{
		Type:        "comment.created",
		CommentID:   "comment-1",
		PostID:      "post-1",
		AuthorID:    "commenter",
		PostAuthorID: "post-author",
		// ParentCommentID empty → top-level comment
	})

	err := c.processMessage(context.Background(), msg)
	assert.NoError(t, err)
	repo.AssertExpectations(t)
}

func TestProcessCommentCreated_CommentReply(t *testing.T) {
	repo := &mockNotifRepo{}
	repo.On("CreateNotification",
		mock.Anything,
		"parent-author", "commenter", "comment_reply", "comment-2", "comment",
	).Return(nil)

	c := NewConsumer([]string{"localhost:59999"}, repo, noopRedis(), zap.NewNop())

	msg := kafkaMsg(commentCreatedEvent{
		Type:                  "comment.created",
		CommentID:             "comment-2",
		PostID:                "post-1",
		AuthorID:              "commenter",
		ParentCommentID:       "comment-1",
		PostAuthorID:          "post-author",
		ParentCommentAuthorID: "parent-author",
	})

	err := c.processMessage(context.Background(), msg)
	assert.NoError(t, err)
	repo.AssertExpectations(t)
	// post-author should NOT be notified (NOTF-01 only fires for top-level comments)
	repo.AssertNotCalled(t, "CreateNotification",
		mock.Anything, "post-author", mock.Anything, "post_reply", mock.Anything, mock.Anything)
}

func TestProcessCommentCreated_SelfPost_NoNotification(t *testing.T) {
	repo := &mockNotifRepo{}

	c := NewConsumer([]string{"localhost:59999"}, repo, noopRedis(), zap.NewNop())

	// AuthorID == PostAuthorID → self-notification, should not notify
	msg := kafkaMsg(commentCreatedEvent{
		Type:         "comment.created",
		CommentID:    "comment-3",
		PostID:       "post-1",
		AuthorID:     "same-user",
		PostAuthorID: "same-user",
	})

	err := c.processMessage(context.Background(), msg)
	assert.NoError(t, err)
	repo.AssertNotCalled(t, "CreateNotification")
}

func TestProcessCommentCreated_SelfReply_NoNotification(t *testing.T) {
	repo := &mockNotifRepo{}

	c := NewConsumer([]string{"localhost:59999"}, repo, noopRedis(), zap.NewNop())

	// AuthorID == ParentCommentAuthorID → self-reply, should not notify
	msg := kafkaMsg(commentCreatedEvent{
		Type:                  "comment.created",
		CommentID:             "comment-4",
		PostID:                "post-1",
		AuthorID:              "same-user",
		ParentCommentID:       "parent-1",
		PostAuthorID:          "post-author",
		ParentCommentAuthorID: "same-user",
	})

	err := c.processMessage(context.Background(), msg)
	assert.NoError(t, err)
	// Neither post_reply (top-level only) nor comment_reply (self-reply blocked)
	repo.AssertNotCalled(t, "CreateNotification")
}

func TestProcessCommentCreated_BothNotifications(t *testing.T) {
	repo := &mockNotifRepo{}
	// When ParentCommentID is set, ONLY the parent comment author is notified
	// (NOTF-02), NOT the post author (NOTF-01 is only for top-level comments).
	repo.On("CreateNotification",
		mock.Anything,
		"parent-author", "commenter", "comment_reply", "comment-5", "comment",
	).Return(nil)

	c := NewConsumer([]string{"localhost:59999"}, repo, noopRedis(), zap.NewNop())

	msg := kafkaMsg(commentCreatedEvent{
		Type:                  "comment.created",
		CommentID:             "comment-5",
		PostID:                "post-1",
		AuthorID:              "commenter",
		ParentCommentID:       "comment-1",
		PostAuthorID:          "post-author",       // different from commenter
		ParentCommentAuthorID: "parent-author",     // different from commenter
	})

	err := c.processMessage(context.Background(), msg)
	assert.NoError(t, err)
	repo.AssertExpectations(t)
	// post-author must NOT be notified for a nested reply
	repo.AssertNotCalled(t, "CreateNotification",
		mock.Anything, "post-author", mock.Anything, "post_reply", mock.Anything, mock.Anything)
}

func TestProcessMessage_UnknownType(t *testing.T) {
	repo := &mockNotifRepo{}

	c := NewConsumer([]string{"localhost:59999"}, repo, noopRedis(), zap.NewNop())

	msg := kafkaMsg(map[string]string{
		"type": "unknown.event",
	})

	err := c.processMessage(context.Background(), msg)
	assert.NoError(t, err)
	repo.AssertNotCalled(t, "CreateNotification")
}

func TestProcessMessage_MalformedJSON(t *testing.T) {
	repo := &mockNotifRepo{}

	c := NewConsumer([]string{"localhost:59999"}, repo, noopRedis(), zap.NewNop())

	msg := kafka.Message{Value: []byte("{invalid json{{{")}

	err := c.processMessage(context.Background(), msg)
	assert.NoError(t, err) // malformed messages are skipped, not failed
	repo.AssertNotCalled(t, "CreateNotification")
}

// TestConsumerRunIsNonBlocking verifies NOTF-05: consumer.Run must not block
// the calling goroutine when the context is cancelled. This proves the
// `go consumer.NewConsumer(...).Run(cancelCtx)` pattern in main.go is correct.
func TestConsumerRunIsNonBlocking(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately before Run is called

	repo := &mockNotifRepo{}
	rdb := goredis.NewClient(&goredis.Options{Addr: "localhost:59999"})
	c := NewConsumer([]string{"localhost:59999"}, repo, rdb, zap.NewNop())

	done := make(chan struct{})
	go func() {
		c.Run(ctx)
		close(done)
	}()

	select {
	case <-done:
		// Run returned promptly — NOTF-05 satisfied
	case <-time.After(200 * time.Millisecond):
		t.Fatal("consumer.Run did not return after context cancellation — NOTF-05 violated")
	}
	repo.AssertNotCalled(t, "CreateNotification")
}
