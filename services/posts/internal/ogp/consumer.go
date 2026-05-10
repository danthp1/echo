package ogp

import (
	"context"
	"encoding/json"
	"time"

	kafka "github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

// PostUpdater is the interface for updating OGP data on a post.
type PostUpdater interface {
	UpdateOGP(ctx context.Context, postID, ogTitle, ogImage string) error
}

// Consumer reads post.created events from Kafka and scrapes OGP for link posts.
type Consumer struct {
	brokers  []string
	postRepo PostUpdater
	logger   *zap.Logger
}

// NewConsumer creates an OGP scraper consumer.
func NewConsumer(brokers []string, postRepo PostUpdater, logger *zap.Logger) *Consumer {
	return &Consumer{
		brokers:  brokers,
		postRepo: postRepo,
		logger:   logger,
	}
}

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
	PostType    string `json:"post_type"`
}

// Run starts the Kafka consumer loop. Blocks until ctx is cancelled.
func (c *Consumer) Run(ctx context.Context) {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  c.brokers,
		GroupID:  "ogp-scraper-posts", // MUST differ from "search-service-posts"
		Topic:    "posts.events",
		MaxBytes: 10e6,
	})
	defer r.Close()

	c.logger.Info("OGP consumer started",
		zap.String("topic", "posts.events"),
		zap.String("group", "ogp-scraper-posts"),
	)

	for {
		msg, err := r.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				c.logger.Info("OGP consumer shutting down")
				return
			}
			c.logger.Error("OGP kafka fetch error", zap.Error(err))
			continue
		}

		if err := c.processMessage(ctx, msg); err != nil {
			c.logger.Error("OGP process failed -- committing offset to avoid blocking",
				zap.Int64("offset", msg.Offset),
				zap.Error(err))
			// Commit even on failure per research decision: accept failure, leave og fields NULL
		}

		// WR-06: use a fresh non-cancellable context for CommitMessages so that a
		// SIGTERM-triggered context cancellation does not prevent the offset from
		// advancing after a successful processMessage+UpdateOGP.
		commitCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		if err := r.CommitMessages(commitCtx, msg); err != nil {
			c.logger.Error("OGP kafka commit failed", zap.Error(err))
		}
		cancel()
	}
}

func (c *Consumer) processMessage(ctx context.Context, msg kafka.Message) error {
	var env eventEnvelope
	if err := json.Unmarshal(msg.Value, &env); err != nil {
		c.logger.Warn("OGP: unrecognized event payload -- skipping", zap.Error(err))
		return nil // skip malformed
	}

	if env.Type != "post.created" {
		return nil // only process post.created
	}

	var e postCreatedEvent
	if err := json.Unmarshal(msg.Value, &e); err != nil {
		c.logger.Warn("OGP: failed to unmarshal post.created -- skipping", zap.Error(err))
		return nil
	}

	// Only scrape link posts
	if e.PostType != "link" {
		c.logger.Debug("OGP: skipping non-link post", zap.String("post_type", e.PostType), zap.String("post_id", e.PostID))
		return nil
	}

	if e.URL == "" {
		c.logger.Debug("OGP: link post has empty URL -- skipping", zap.String("post_id", e.PostID))
		return nil
	}

	// Scrape OGP tags (includes SSRF blocklist check)
	result := Scrape(ctx, e.URL)
	if result.Title == "" && result.Image == "" {
		c.logger.Debug("OGP: no tags found", zap.String("post_id", e.PostID), zap.String("url", e.URL))
		return nil // nothing to update
	}

	// Update post with OGP data
	if err := c.postRepo.UpdateOGP(ctx, e.PostID, result.Title, result.Image); err != nil {
		c.logger.Error("OGP: UpdateOGP failed", zap.String("post_id", e.PostID), zap.Error(err))
		return err
	}

	c.logger.Info("OGP: scraped successfully",
		zap.String("post_id", e.PostID),
		zap.String("og_title", result.Title),
	)
	return nil
}
