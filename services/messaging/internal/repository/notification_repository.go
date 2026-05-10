// Package repository provides data access interfaces and types for the messaging service.
package repository

import (
	"context"
	"errors"
	"time"
)

// ErrNotificationNotFound is returned when a notification row is not found or does not
// belong to the requesting user.
var ErrNotificationNotFound = errors.New("notification not found")

// Notification is the domain model for a single notification row.
type Notification struct {
	ID            string
	UserID        string
	ActorID       string
	Type          string
	ReferenceID   string
	ReferenceType string
	ReadAt        *time.Time
	CreatedAt     time.Time
}

// NotificationsRepository defines the persistence operations for notifications.
// The concrete PostgreSQL implementation lives alongside this interface so the service
// layer and consumer layer can import a single package.
type NotificationsRepository interface {
	// CreateNotification inserts a notification row.
	// The underlying INSERT uses ON CONFLICT DO NOTHING so duplicate events from
	// Kafka redelivery are silently ignored.
	CreateNotification(ctx context.Context, userID, actorID, notifType, referenceID, referenceType string) error

	// ListNotifications returns paginated notifications for a user, newest first.
	// cursor is an RFC3339Nano timestamp; pass "" for the first page.
	ListNotifications(ctx context.Context, userID string, limit int, cursor string) ([]*Notification, error)

	// MarkNotificationRead marks a single notification as read.
	// Returns ErrNotificationNotFound if the notification does not exist or belongs
	// to a different user.
	MarkNotificationRead(ctx context.Context, notificationID, userID string) error

	// CountUnreadNotifications returns the number of unread notifications for a user.
	// Used as the DB fallback when the Redis cache misses.
	CountUnreadNotifications(ctx context.Context, userID string) (int64, error)
}
