// Package consumer reads Kafka events for the messaging service.
// It routes comment.created events to create notification rows for post authors
// (NOTF-01) and parent comment authors (NOTF-02).
package consumer

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

// NotifRepoInterface decouples the consumer from the concrete repository type.
// Only the CreateNotification operation is needed by the consumer.
type NotifRepoInterface interface {
	CreateNotification(ctx context.Context, userID, actorID, notifType, referenceID, referenceType string) error
}

// Consumer reads from the comment.created Kafka topic and creates notification rows.
type Consumer struct {
	brokers   []string
	notifRepo NotifRepoInterface
	rdb       *redis.Client
	logger    *zap.Logger
}

// NewConsumer creates a new Kafka consumer for the messaging/notifications pipeline.
func NewConsumer(brokers []string, notifRepo NotifRepoInterface, rdb *redis.Client, logger *zap.Logger) *Consumer {
	return &Consumer{
		brokers:   brokers,
		notifRepo: notifRepo,
		rdb:       rdb,
		logger:    logger,
	}
}

// Run starts the Kafka consumer loop. Blocks until ctx is cancelled.
// Uses FetchMessage/CommitMessages (NOT ReadMessage) for at-least-once guarantees.
// CreateNotification uses ON CONFLICT DO NOTHING so Kafka redelivery is safe.
func (c *Consumer) Run(ctx context.Context) {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  c.brokers,
		GroupID:  "messaging-service-comments",
		Topic:    "comment.created",
		MaxBytes: 10e6,
	})
	defer r.Close()

	c.logger.Info("kafka consumer started",
		zap.String("topic", "comment.created"),
		zap.String("group", "messaging-service-comments"))

	for {
		msg, err := r.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				c.logger.Info("kafka consumer shutting down")
				return // clean shutdown via context cancel
			}
			c.logger.Error("kafka fetch error", zap.Error(err))
			continue
		}

		if err := c.processMessage(ctx, msg); err != nil {
			c.logger.Error("failed to process message -- NOT committing offset",
				zap.String("topic", msg.Topic),
				zap.Int64("offset", msg.Offset),
				zap.Error(err))
			continue // do NOT commit — Kafka redelivers this message
		}

		if err := r.CommitMessages(ctx, msg); err != nil {
			c.logger.Error("failed to commit kafka offset", zap.Error(err))
		}
	}
}

// Event envelope types for JSON deserialization.

type eventEnvelope struct {
	Type string `json:"type"`
}

type commentCreatedEvent struct {
	Type                  string `json:"type"`
	CommentID             string `json:"comment_id"`
	PostID                string `json:"post_id"`
	AuthorID              string `json:"author_id"`
	ParentCommentID       string `json:"parent_comment_id"`
	PostAuthorID          string `json:"post_author_id"`
	ParentCommentAuthorID string `json:"parent_comment_author_id"`
}

// processMessage dispatches an incoming Kafka message to the appropriate handler.
// Malformed messages are skipped (return nil) so they do not block offset advancement.
func (c *Consumer) processMessage(ctx context.Context, msg kafka.Message) error {
	var env eventEnvelope
	if err := json.Unmarshal(msg.Value, &env); err != nil {
		c.logger.Warn("unrecognized event payload -- skipping", zap.Error(err))
		return nil // malformed messages do not block offset
	}
	switch env.Type {
	case "comment.created":
		var e commentCreatedEvent
		if err := json.Unmarshal(msg.Value, &e); err != nil {
			return nil // malformed, skip
		}
		return c.processCommentCreated(ctx, e)
	default:
		c.logger.Debug("unknown event type -- ignoring", zap.String("type", env.Type))
		return nil // unknown types do not block offset advancement
	}
}

// processCommentCreated routes a comment.created event to create notification rows.
//
// NOTF-01: top-level comment on a post — notify post author.
//
//	Conditions: no parent comment (top-level), post_author_id known,
//	not self-notification (author != post_author).
//
// NOTF-02: reply to another user's comment — notify parent comment author.
//
//	Conditions: has a parent comment, parent_comment_author_id known,
//	not self-notification (author != parent_comment_author).
//
// Both cases increment the Redis unread counter. Redis INCR failure is non-fatal
// (logged as WARN) because the DB is the authoritative source; the counter is
// rebuilt from the DB on cache miss.
func (c *Consumer) processCommentCreated(ctx context.Context, e commentCreatedEvent) error {
	// NOTF-01: top-level comment → notify post author
	if e.ParentCommentID == "" && e.PostAuthorID != "" && e.PostAuthorID != e.AuthorID {
		if err := c.notifRepo.CreateNotification(ctx,
			e.PostAuthorID, e.AuthorID, "post_reply", e.CommentID, "comment",
		); err != nil {
			return err
		}
		key := fmt.Sprintf("unread:notif:%s", e.PostAuthorID)
		if _, err := c.rdb.Incr(ctx, key).Result(); err != nil {
			c.logger.Warn("redis INCR failed for notification counter",
				zap.String("user_id", e.PostAuthorID), zap.Error(err))
		}
	}

	// NOTF-02: reply to a comment → notify parent comment author
	if e.ParentCommentID != "" && e.ParentCommentAuthorID != "" && e.ParentCommentAuthorID != e.AuthorID {
		if err := c.notifRepo.CreateNotification(ctx,
			e.ParentCommentAuthorID, e.AuthorID, "comment_reply", e.CommentID, "comment",
		); err != nil {
			return err
		}
		key := fmt.Sprintf("unread:notif:%s", e.ParentCommentAuthorID)
		if _, err := c.rdb.Incr(ctx, key).Result(); err != nil {
			c.logger.Warn("redis INCR failed for notification counter",
				zap.String("user_id", e.ParentCommentAuthorID), zap.Error(err))
		}
	}

	return nil
}
