package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotificationNotFound is returned when no notification matches the query.
var ErrNotificationNotFound = errors.New("notification not found")

// Notification represents a row in the notifications table.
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
type NotificationsRepository interface {
	// CreateNotification inserts a new notification. Idempotent via
	// ON CONFLICT (user_id, reference_id, type) DO NOTHING — safe for Kafka redelivery.
	CreateNotification(ctx context.Context, userID, actorID, notifType, referenceID, referenceType string) error

	// ListNotifications returns notifications for userID ordered by created_at DESC.
	// cursor is a RFC3339Nano timestamp (empty = first page). limit defaults to 20 if 0.
	ListNotifications(ctx context.Context, userID string, limit int, cursor string) ([]*Notification, error)

	// MarkNotificationRead marks a specific notification as read for userID.
	// Returns ErrNotificationNotFound if the notification does not exist or is already read.
	MarkNotificationRead(ctx context.Context, notificationID, userID string) error

	// CountUnreadNotifications returns the total count of unread notifications for userID.
	CountUnreadNotifications(ctx context.Context, userID string) (int64, error)
}

// postgresNotificationsRepository is the PostgreSQL implementation of NotificationsRepository.
type postgresNotificationsRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresNotificationsRepository creates a new PostgreSQL-backed NotificationsRepository.
func NewPostgresNotificationsRepository(pool *pgxpool.Pool) NotificationsRepository {
	return &postgresNotificationsRepository{pool: pool}
}

// CreateNotification inserts a notification row. The ON CONFLICT DO NOTHING ensures
// idempotency — if the same notification is delivered twice (e.g., Kafka redelivery)
// the duplicate is silently ignored.
func (r *postgresNotificationsRepository) CreateNotification(
	ctx context.Context,
	userID, actorID, notifType, referenceID, referenceType string,
) error {
	const query = `
		INSERT INTO notifications (user_id, actor_id, type, reference_id, reference_type)
		VALUES ($1::uuid, $2::uuid, $3::notif_type, $4::uuid, $5)
		ON CONFLICT (user_id, reference_id, type) DO NOTHING`

	_, err := r.pool.Exec(ctx, query, userID, actorID, notifType, referenceID, referenceType)
	if err != nil {
		return fmt.Errorf("create notification: %w", err)
	}

	return nil
}

// ListNotifications returns a page of notifications for userID.
func (r *postgresNotificationsRepository) ListNotifications(
	ctx context.Context,
	userID string,
	limit int,
	cursor string,
) ([]*Notification, error) {
	if limit <= 0 {
		limit = 20
	}

	var (
		rows pgx.Rows
		err  error
	)

	const baseQuery = `
		SELECT id, user_id, actor_id, type, reference_id, reference_type, read_at, created_at
		FROM notifications
		WHERE user_id = $1::uuid`

	if cursor == "" {
		rows, err = r.pool.Query(ctx,
			baseQuery+` ORDER BY created_at DESC LIMIT $2`,
			userID, limit,
		)
	} else {
		rows, err = r.pool.Query(ctx,
			baseQuery+` AND created_at < $2::timestamptz ORDER BY created_at DESC LIMIT $3`,
			userID, cursor, limit,
		)
	}
	if err != nil {
		return nil, fmt.Errorf("list notifications query: %w", err)
	}
	defer rows.Close()

	var notifs []*Notification
	for rows.Next() {
		n := &Notification{}
		if err := rows.Scan(
			&n.ID,
			&n.UserID,
			&n.ActorID,
			&n.Type,
			&n.ReferenceID,
			&n.ReferenceType,
			&n.ReadAt,
			&n.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan notification: %w", err)
		}
		notifs = append(notifs, n)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list notifications rows: %w", err)
	}

	return notifs, nil
}

// MarkNotificationRead sets read_at = now() on the notification identified by
// notificationID where user_id = userID and read_at IS NULL.
// Returns ErrNotificationNotFound if no matching unread notification exists.
func (r *postgresNotificationsRepository) MarkNotificationRead(
	ctx context.Context,
	notificationID, userID string,
) error {
	const query = `
		UPDATE notifications
		SET read_at = now()
		WHERE id = $1::uuid AND user_id = $2::uuid AND read_at IS NULL`

	tag, err := r.pool.Exec(ctx, query, notificationID, userID)
	if err != nil {
		return fmt.Errorf("mark notification read: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return ErrNotificationNotFound
	}

	return nil
}

// CountUnreadNotifications returns the total count of unread notifications for userID.
func (r *postgresNotificationsRepository) CountUnreadNotifications(
	ctx context.Context,
	userID string,
) (int64, error) {
	const query = `SELECT COUNT(*) FROM notifications WHERE user_id = $1::uuid AND read_at IS NULL`

	var count int64
	if err := r.pool.QueryRow(ctx, query, userID).Scan(&count); err != nil {
		return 0, fmt.Errorf("count unread notifications: %w", err)
	}

	return count, nil
}
