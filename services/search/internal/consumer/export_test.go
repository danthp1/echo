//go:build !production

package consumer

import (
	"context"

	"github.com/segmentio/kafka-go"
)

// ProcessMessageExported exposes processMessage for testing.
func (c *Consumer) ProcessMessageExported(ctx context.Context, msg kafka.Message) error {
	return c.processMessage(ctx, msg)
}
