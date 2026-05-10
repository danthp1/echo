//go:build integration

package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dthoesen/reddit-clone/services/messaging/internal/repository"
)

// Note: testPool and TestMain are defined in message_repository_test.go.
// This file contains notification-specific integration tests in the same package.

// ─── Notification Repository Tests ───────────────────────────────────────────

func TestCreateNotification_Success(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewPostgresNotificationsRepository(testPool)

	userID := "d0000000-0000-0000-0000-000000000001"
	actorID := "e0000000-0000-0000-0000-000000000001"
	refID := "f0000000-0000-0000-0000-000000000001"

	err := repo.CreateNotification(ctx, userID, actorID, "post_reply", refID, "comment")
	require.NoError(t, err)

	// Verify via list
	notifs, err := repo.ListNotifications(ctx, userID, 20, "")
	require.NoError(t, err)
	require.NotEmpty(t, notifs)

	var found *repository.Notification
	for _, n := range notifs {
		if n.ReferenceID == refID && n.Type == "post_reply" {
			found = n
			break
		}
	}
	require.NotNil(t, found, "should find the created notification")
	assert.Equal(t, userID, found.UserID)
	assert.Equal(t, actorID, found.ActorID)
	assert.Equal(t, "post_reply", found.Type)
	assert.Equal(t, refID, found.ReferenceID)
	assert.Equal(t, "comment", found.ReferenceType)
	assert.Nil(t, found.ReadAt)
}

func TestCreateNotification_Idempotent(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewPostgresNotificationsRepository(testPool)

	userID := "d0000000-0000-0000-0000-000000000002"
	actorID := "e0000000-0000-0000-0000-000000000002"
	refID := "f0000000-0000-0000-0000-000000000002"

	// Create notification twice with same user_id, reference_id, type
	err := repo.CreateNotification(ctx, userID, actorID, "comment_reply", refID, "comment")
	require.NoError(t, err)

	err = repo.CreateNotification(ctx, userID, actorID, "comment_reply", refID, "comment")
	require.NoError(t, err, "second insert should be idempotent via ON CONFLICT DO NOTHING")

	// Should only have 1 notification (not 2)
	notifs, err := repo.ListNotifications(ctx, userID, 20, "")
	require.NoError(t, err)

	count := 0
	for _, n := range notifs {
		if n.ReferenceID == refID && n.Type == "comment_reply" {
			count++
		}
	}
	assert.Equal(t, 1, count, "ON CONFLICT DO NOTHING should prevent duplicate notifications")
}

func TestListNotifications_Paginated(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewPostgresNotificationsRepository(testPool)

	userID := "d0000000-0000-0000-0000-000000000003"
	actorID := "e0000000-0000-0000-0000-000000000003"

	// Create 5 notifications with unique reference IDs
	refIDs := []string{
		"f0000000-0000-0000-0003-000000000001",
		"f0000000-0000-0000-0003-000000000002",
		"f0000000-0000-0000-0003-000000000003",
		"f0000000-0000-0000-0003-000000000004",
		"f0000000-0000-0000-0003-000000000005",
	}
	for _, refID := range refIDs {
		err := repo.CreateNotification(ctx, userID, actorID, "post_reply", refID, "comment")
		require.NoError(t, err)
		time.Sleep(2 * time.Millisecond)
	}

	// Get first page (limit 3)
	page1, err := repo.ListNotifications(ctx, userID, 3, "")
	require.NoError(t, err)
	assert.Len(t, page1, 3)

	// Use last item's created_at as cursor for second page
	cursor := page1[len(page1)-1].CreatedAt.Format("2006-01-02T15:04:05.999999999Z07:00")
	page2, err := repo.ListNotifications(ctx, userID, 3, cursor)
	require.NoError(t, err)
	assert.Len(t, page2, 2, "second page should have remaining 2 notifications")
}

func TestMarkNotificationRead_Success(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewPostgresNotificationsRepository(testPool)

	userID := "d0000000-0000-0000-0000-000000000004"
	actorID := "e0000000-0000-0000-0000-000000000004"
	refID := "f0000000-0000-0000-0000-000000000004"

	err := repo.CreateNotification(ctx, userID, actorID, "dm", refID, "message")
	require.NoError(t, err)

	// Get notification ID
	notifs, err := repo.ListNotifications(ctx, userID, 20, "")
	require.NoError(t, err)

	var notifID string
	for _, n := range notifs {
		if n.ReferenceID == refID {
			notifID = n.ID
			break
		}
	}
	require.NotEmpty(t, notifID, "should find notification to mark read")

	err = repo.MarkNotificationRead(ctx, notifID, userID)
	require.NoError(t, err)

	// Verify read_at is set
	updatedNotifs, err := repo.ListNotifications(ctx, userID, 20, "")
	require.NoError(t, err)
	for _, n := range updatedNotifs {
		if n.ID == notifID {
			assert.NotNil(t, n.ReadAt, "notification should now have a non-nil read_at")
			return
		}
	}
	t.Fatal("could not find notification after marking read")
}

func TestMarkNotificationRead_NotFound(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewPostgresNotificationsRepository(testPool)

	// Non-existent notification ID
	userID := "d0000000-0000-0000-0000-000000000005"
	err := repo.MarkNotificationRead(ctx, "00000000-0000-0000-0000-000000000000", userID)

	assert.ErrorIs(t, err, repository.ErrNotificationNotFound)
}

func TestCountUnreadNotifications(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewPostgresNotificationsRepository(testPool)

	userID := "d0000000-0000-0000-0000-000000000006"
	actorID := "e0000000-0000-0000-0000-000000000006"

	// Create 3 notifications with unique reference IDs
	refIDs := []string{
		"f0000000-0000-0000-0006-000000000001",
		"f0000000-0000-0000-0006-000000000002",
		"f0000000-0000-0000-0006-000000000003",
	}
	for _, refID := range refIDs {
		err := repo.CreateNotification(ctx, userID, actorID, "post_reply", refID, "comment")
		require.NoError(t, err)
	}

	// Mark 1 as read
	notifs, err := repo.ListNotifications(ctx, userID, 20, "")
	require.NoError(t, err)

	var toRead string
	for _, n := range notifs {
		for _, refID := range refIDs {
			if n.ReferenceID == refID {
				toRead = n.ID
				break
			}
		}
		if toRead != "" {
			break
		}
	}
	require.NotEmpty(t, toRead)
	err = repo.MarkNotificationRead(ctx, toRead, userID)
	require.NoError(t, err)

	// Count unread — should be 2
	count, err := repo.CountUnreadNotifications(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, int64(2), count)
}
