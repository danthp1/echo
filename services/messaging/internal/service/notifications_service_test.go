package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	messagingv1 "github.com/dthoesen/reddit-clone/gen/go/messaging/v1"
	"github.com/dthoesen/reddit-clone/services/messaging/internal/repository"
	"github.com/dthoesen/reddit-clone/services/messaging/internal/service"
)

// Note: TestMain, authCtx, mockMessagesRepository, mockNotificationsRepository,
// and testRedisClient are all defined in messaging_service_test.go (same package).

func TestGetUnreadNotificationCount_CacheMiss(t *testing.T) {
	ctx := authCtx("cache-miss-user-notif")
	notifRepo := &mockNotificationsRepository{}

	// Ensure key does not exist
	redisKey := "unread:notif:cache-miss-user-notif"
	testRedisClient.Del(context.Background(), redisKey) //nolint:errcheck

	notifRepo.On("CountUnreadNotifications", ctx, "cache-miss-user-notif").Return(int64(3), nil)

	svc := service.NewNotificationsServer(notifRepo, testRedisClient, zap.NewNop())
	resp, err := svc.GetUnreadNotificationCount(ctx, &messagingv1.GetUnreadNotificationCountRequest{})

	require.NoError(t, err)
	assert.Equal(t, int64(3), resp.Count)

	// Verify Redis key was seeded
	val, err := testRedisClient.Get(context.Background(), redisKey).Result()
	require.NoError(t, err)
	assert.Equal(t, "3", val)

	// Cleanup
	testRedisClient.Del(context.Background(), redisKey) //nolint:errcheck

	notifRepo.AssertExpectations(t)
}

func TestMarkNotificationRead_Success(t *testing.T) {
	ctx := authCtx("user-notif")
	notifRepo := &mockNotificationsRepository{}

	// Pre-set Redis unread notification counter to 5
	redisKey := "unread:notif:user-notif"
	err := testRedisClient.Set(context.Background(), redisKey, 5, 0).Err()
	require.NoError(t, err)
	defer testRedisClient.Del(context.Background(), redisKey) //nolint:errcheck

	notifRepo.On("MarkNotificationRead", mock.Anything, "notif-1", "user-notif").Return(nil)

	svc := service.NewNotificationsServer(notifRepo, testRedisClient, zap.NewNop())
	resp, err := svc.MarkNotificationRead(ctx, &messagingv1.MarkNotificationReadRequest{
		NotificationId: "notif-1",
	})

	require.NoError(t, err)
	require.NotNil(t, resp)

	// Verify Redis counter decremented from 5 to 4
	val, err := testRedisClient.Get(context.Background(), redisKey).Result()
	require.NoError(t, err)
	assert.Equal(t, "4", val)

	notifRepo.AssertExpectations(t)
}

func TestMarkNotificationRead_NotFound(t *testing.T) {
	ctx := authCtx("user-notif-nf")
	notifRepo := &mockNotificationsRepository{}

	notifRepo.On("MarkNotificationRead", mock.Anything, "notif-missing", "user-notif-nf").Return(repository.ErrNotificationNotFound)

	svc := service.NewNotificationsServer(notifRepo, noopRedis(), zap.NewNop())
	_, err := svc.MarkNotificationRead(ctx, &messagingv1.MarkNotificationReadRequest{
		NotificationId: "notif-missing",
	})

	require.Error(t, err)
	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.NotFound, st.Code())
	notifRepo.AssertExpectations(t)
}

func TestListNotifications_Success(t *testing.T) {
	ctx := authCtx("user-a")
	notifRepo := &mockNotificationsRepository{}

	now := time.Now()
	notifications := []*repository.Notification{
		{
			ID:            "notif-1",
			UserID:        "user-a",
			ActorID:       "user-b",
			Type:          "post_reply",
			ReferenceID:   "comment-1",
			ReferenceType: "comment",
			CreatedAt:     now,
		},
	}
	notifRepo.On("ListNotifications", ctx, "user-a", 20, "").Return(notifications, nil)

	svc := service.NewNotificationsServer(notifRepo, noopRedis(), zap.NewNop())
	resp, err := svc.ListNotifications(ctx, &messagingv1.ListNotificationsRequest{})

	require.NoError(t, err)
	require.Len(t, resp.Notifications, 1)
	assert.Equal(t, "notif-1", resp.Notifications[0].Id)
	assert.Equal(t, "user-b", resp.Notifications[0].ActorId)
	assert.Equal(t, "post_reply", resp.Notifications[0].Type)
	assert.Equal(t, "comment-1", resp.Notifications[0].ReferenceId)
	assert.Equal(t, "comment", resp.Notifications[0].ReferenceType)

	notifRepo.AssertExpectations(t)
}
