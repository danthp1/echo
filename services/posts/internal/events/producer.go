// Package events provides a Kafka event producer for publishing post, community,
// and vote domain events to downstream consumers (e.g., the Search service).
package events

import (
	"context"
	"encoding/json"
	"time"

	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

// EventProducer publishes domain events to Kafka topics.
type EventProducer struct {
	writer *kafka.Writer
	logger *zap.Logger
}

// NewEventProducer creates a new EventProducer connected to the given brokers.
// Uses LeastBytes load balancing and RequireOne acknowledgement for reliable delivery.
func NewEventProducer(brokers []string, logger *zap.Logger) *EventProducer {
	return &EventProducer{
		writer: &kafka.Writer{
			Addr:         kafka.TCP(brokers...),
			Balancer:     &kafka.LeastBytes{},
			RequiredAcks: kafka.RequireOne,
			MaxAttempts:  3,
		},
		logger: logger,
	}
}

// Produce serializes payload as JSON and writes it to the given Kafka topic.
// Errors are logged but not returned — event production is fire-and-forget.
func (p *EventProducer) Produce(ctx context.Context, topic, key string, payload any) {
	value, err := json.Marshal(payload)
	if err != nil {
		p.logger.Error("failed to marshal event payload",
			zap.String("topic", topic), zap.Error(err))
		return
	}
	msg := kafka.Message{
		Topic: topic,
		Key:   []byte(key),
		Value: value,
		Time:  time.Now(),
	}
	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		p.logger.Error("failed to produce kafka event",
			zap.String("topic", topic),
			zap.String("key", key),
			zap.Error(err))
	}
}

// Close flushes pending messages and closes the Kafka writer.
func (p *EventProducer) Close() error {
	return p.writer.Close()
}
