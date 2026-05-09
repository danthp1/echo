package consumer

import (
	"context"
	"encoding/json"

	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

// IndexerInterface defines the Elasticsearch operations the consumer needs.
// The concrete *indexer.Indexer satisfies this interface implicitly.
type IndexerInterface interface {
	UpsertPost(ctx context.Context, postID, communityID, authorID, title, body string) error
	UpdatePost(ctx context.Context, postID, title, body string) error
	DeletePost(ctx context.Context, postID string) error
	UpsertCommunity(ctx context.Context, communityID, name, slug, description string) error
}

// Consumer reads from the posts.events Kafka topic and routes events to the ES indexer.
type Consumer struct {
	brokers []string
	indexer IndexerInterface
	logger  *zap.Logger
}

// NewConsumer creates a new Kafka consumer for the search service.
func NewConsumer(brokers []string, idx IndexerInterface, logger *zap.Logger) *Consumer {
	return &Consumer{
		brokers: brokers,
		indexer: idx,
		logger:  logger,
	}
}

// Run starts the Kafka consumer loop. Blocks until ctx is cancelled.
// Uses FetchMessage/CommitMessages (NOT ReadMessage) for at-least-once guarantees.
// ES upserts are idempotent -- redelivery after failure is safe.
func (c *Consumer) Run(ctx context.Context) {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  c.brokers,
		GroupID:  "search-service-posts",
		Topic:    "posts.events",
		MaxBytes: 10e6,
	})
	defer r.Close()

	c.logger.Info("kafka consumer started", zap.String("topic", "posts.events"), zap.String("group", "search-service-posts"))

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
			continue // do NOT commit -- Kafka redelivers this message
		}

		if err := r.CommitMessages(ctx, msg); err != nil {
			c.logger.Error("failed to commit kafka offset", zap.Error(err))
		}
	}
}

// Event envelope types for JSON deserialization

type eventEnvelope struct {
	Type string `json:"type"`
}

type postCreatedEvent struct {
	Type        string `json:"type"`
	PostID      string `json:"post_id"`
	CommunityID string `json:"community_id"`
	AuthorID    string `json:"author_id"`
	Title       string `json:"title"`
	Body        string `json:"body"`
	URL         string `json:"url"`
}

type postUpdatedEvent struct {
	Type   string `json:"type"`
	PostID string `json:"post_id"`
	Title  string `json:"title"`
	Body   string `json:"body"`
}

type postDeletedEvent struct {
	Type   string `json:"type"`
	PostID string `json:"post_id"`
}

type communityCreatedEvent struct {
	Type        string `json:"type"`
	CommunityID string `json:"community_id"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	CreatorID   string `json:"creator_id"`
	Description string `json:"description"`
}

func (c *Consumer) processMessage(ctx context.Context, msg kafka.Message) error {
	var env eventEnvelope
	if err := json.Unmarshal(msg.Value, &env); err != nil {
		c.logger.Warn("unrecognized event payload -- skipping", zap.Error(err))
		return nil // malformed messages do not block offset
	}

	switch env.Type {
	case "post.created":
		var e postCreatedEvent
		if err := json.Unmarshal(msg.Value, &e); err != nil {
			return nil // malformed, skip
		}
		return c.indexer.UpsertPost(ctx, e.PostID, e.CommunityID, e.AuthorID, e.Title, e.Body)
	case "post.updated":
		var e postUpdatedEvent
		if err := json.Unmarshal(msg.Value, &e); err != nil {
			return nil
		}
		return c.indexer.UpdatePost(ctx, e.PostID, e.Title, e.Body)
	case "post.deleted":
		var e postDeletedEvent
		if err := json.Unmarshal(msg.Value, &e); err != nil {
			return nil
		}
		return c.indexer.DeletePost(ctx, e.PostID)
	case "community.created":
		var e communityCreatedEvent
		if err := json.Unmarshal(msg.Value, &e); err != nil {
			return nil
		}
		return c.indexer.UpsertCommunity(ctx, e.CommunityID, e.Name, e.Slug, e.Description)
	default:
		c.logger.Debug("unknown event type -- ignoring", zap.String("type", env.Type))
		return nil // unknown types do not block offset advancement
	}
}
