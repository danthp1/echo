package service_test

import (
	"context"
	"log"
	"os"
	"testing"
	"time"

	goredis "github.com/redis/go-redis/v9"
	redismodule "github.com/testcontainers/testcontainers-go/modules/redis"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	messagingv1 "github.com/dthoesen/reddit-clone/gen/go/messaging/v1"
	"github.com/dthoesen/reddit-clone/services/messaging/internal/repository"
	"github.com/dthoesen/reddit-clone/services/messaging/internal/service"
)

// testRedisClient is the shared real Redis client for cache-testing tests.
// It is initialized by TestMain using testcontainers-go.
var testRedisClient *goredis.Client

func TestMain(m *testing.M) {
	ctx := context.Background()
	redisContainer, err := redismodule.Run(ctx, "redis:8.6")
	if err != nil {
		log.Fatalf("failed to start redis container: %v", err)
	}
	defer redisContainer.Terminate(ctx) //nolint:errcheck

	endpoint, err := redisContainer.Endpoint(ctx, "")
	if err != nil {
		log.Fatalf("failed to get redis endpoint: %v", err)
	}
	testRedisClient = goredis.NewClient(&goredis.Options{Addr: endpoint})

	os.Exit(m.Run())
}

// authCtx creates a context with x-user-id metadata for testing.
func authCtx(userID string) context.Context {
	return metadata.NewIncomingContext(context.Background(), metadata.Pairs("x-user-id", userID))
}

// ─── Mock MessagesRepository ───────────────────────────────────────────────────

type mockMessagesRepository struct {
	mock.Mock
}

func (m *mockMessagesRepository) UpsertConversationAndInsertMessage(ctx context.Context, senderID, recipientID, body string) (*repository.Message, error) {
	args := m.Called(ctx, senderID, recipientID, body)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.Message), args.Error(1)
}

func (m *mockMessagesRepository) ListInbox(ctx context.Context, userID string, limit int, cursor string) ([]*repository.ConversationSummary, error) {
	args := m.Called(ctx, userID, limit, cursor)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.ConversationSummary), args.Error(1)
}

func (m *mockMessagesRepository) ListSentMessages(ctx context.Context, senderID string, limit int, cursor string) ([]*repository.Message, error) {
	args := m.Called(ctx, senderID, limit, cursor)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.Message), args.Error(1)
}

func (m *mockMessagesRepository) GetConversation(ctx context.Context, userID, otherUserID string, limit int, cursor string) ([]*repository.Message, error) {
	args := m.Called(ctx, userID, otherUserID, limit, cursor)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.Message), args.Error(1)
}

func (m *mockMessagesRepository) MarkConversationRead(ctx context.Context, userID, otherUserID string) (int64, error) {
	args := m.Called(ctx, userID, otherUserID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *mockMessagesRepository) CountUnreadMessages(ctx context.Context, userID string) (int64, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).(int64), args.Error(1)
}

// ─── Mock NotificationsRepository ────────────────────────────────────────────

type mockNotificationsRepository struct {
	mock.Mock
}

func (m *mockNotificationsRepository) CreateNotification(ctx context.Context, userID, actorID, notifType, referenceID, referenceType string) error {
	args := m.Called(ctx, userID, actorID, notifType, referenceID, referenceType)
	return args.Error(0)
}

func (m *mockNotificationsRepository) ListNotifications(ctx context.Context, userID string, limit int, cursor string) ([]*repository.Notification, error) {
	args := m.Called(ctx, userID, limit, cursor)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.Notification), args.Error(1)
}

func (m *mockNotificationsRepository) MarkNotificationRead(ctx context.Context, notificationID, userID string) error {
	args := m.Called(ctx, notificationID, userID)
	return args.Error(0)
}

func (m *mockNotificationsRepository) CountUnreadNotifications(ctx context.Context, userID string) (int64, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).(int64), args.Error(1)
}

// ─── Helper: unreachable Redis (for fire-and-forget tests) ────────────────────

func noopRedis() *goredis.Client {
	return goredis.NewClient(&goredis.Options{Addr: "localhost:59999"})
}

// ─── Test: SendMessage ────────────────────────────────────────────────────────

func TestSendMessage_Success(t *testing.T) {
	ctx := authCtx("user-a")
	msgRepo := &mockMessagesRepository{}
	notifRepo := &mockNotificationsRepository{}

	now := time.Now()
	msg := &repository.Message{
		ID:             "msg-1",
		ConversationID: "conv-1",
		SenderID:       "user-a",
		Body:           "Hello!",
		CreatedAt:      now,
	}
	msgRepo.On("UpsertConversationAndInsertMessage", ctx, "user-a", "user-b", "Hello!").Return(msg, nil)
	notifRepo.On("CreateNotification", mock.Anything, "user-b", "user-a", "dm", "msg-1", "message").Return(nil)

	svc := service.NewMessagingServer(msgRepo, notifRepo, noopRedis(), zap.NewNop())
	resp, err := svc.SendMessage(ctx, &messagingv1.SendMessageRequest{
		RecipientId: "user-b",
		Body:        "Hello!",
	})

	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, "msg-1", resp.Message.Id)
	assert.Equal(t, "conv-1", resp.Message.ConversationId)
	assert.Equal(t, "user-a", resp.Message.SenderId)
	msgRepo.AssertExpectations(t)
	// notifRepo CreateNotification called async after message insert
}

func TestSendMessage_SelfMessage(t *testing.T) {
	ctx := authCtx("user-a")
	msgRepo := &mockMessagesRepository{}
	notifRepo := &mockNotificationsRepository{}

	svc := service.NewMessagingServer(msgRepo, notifRepo, noopRedis(), zap.NewNop())
	_, err := svc.SendMessage(ctx, &messagingv1.SendMessageRequest{
		RecipientId: "user-a",
		Body:        "Hello self!",
	})

	require.Error(t, err)
	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.InvalidArgument, st.Code())
	msgRepo.AssertNotCalled(t, "UpsertConversationAndInsertMessage")
}

func TestSendMessage_MissingAuth(t *testing.T) {
	ctx := context.Background() // no metadata
	msgRepo := &mockMessagesRepository{}
	notifRepo := &mockNotificationsRepository{}

	svc := service.NewMessagingServer(msgRepo, notifRepo, noopRedis(), zap.NewNop())
	_, err := svc.SendMessage(ctx, &messagingv1.SendMessageRequest{
		RecipientId: "user-b",
		Body:        "Hello!",
	})

	require.Error(t, err)
	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.Unauthenticated, st.Code())
}

func TestSendMessage_ValidationError(t *testing.T) {
	ctx := authCtx("user-a")
	msgRepo := &mockMessagesRepository{}
	notifRepo := &mockNotificationsRepository{}

	svc := service.NewMessagingServer(msgRepo, notifRepo, noopRedis(), zap.NewNop())

	// Empty body
	_, err := svc.SendMessage(ctx, &messagingv1.SendMessageRequest{
		RecipientId: "user-b",
		Body:        "",
	})
	require.Error(t, err)
	st, _ := status.FromError(err)
	assert.Equal(t, codes.InvalidArgument, st.Code())

	// Empty recipient
	_, err = svc.SendMessage(ctx, &messagingv1.SendMessageRequest{
		RecipientId: "",
		Body:        "Hello!",
	})
	require.Error(t, err)
	st, _ = status.FromError(err)
	assert.Equal(t, codes.InvalidArgument, st.Code())
}

func TestListInbox_Success(t *testing.T) {
	ctx := authCtx("user-a")
	msgRepo := &mockMessagesRepository{}
	notifRepo := &mockNotificationsRepository{}

	now := time.Now()
	msg := &repository.Message{
		ID:             "msg-1",
		ConversationID: "conv-1",
		SenderID:       "user-b",
		Body:           "Hey",
		CreatedAt:      now,
	}
	summaries := []*repository.ConversationSummary{
		{
			ConversationID: "conv-1",
			OtherUserID:    "user-b",
			LastMessage:    msg,
			UnreadCount:    2,
			LastMessageAt:  now,
		},
	}
	msgRepo.On("ListInbox", ctx, "user-a", 20, "").Return(summaries, nil)

	svc := service.NewMessagingServer(msgRepo, notifRepo, noopRedis(), zap.NewNop())
	resp, err := svc.ListInbox(ctx, &messagingv1.ListInboxRequest{})

	require.NoError(t, err)
	require.Len(t, resp.Conversations, 1)
	assert.Equal(t, "conv-1", resp.Conversations[0].ConversationId)
	assert.Equal(t, "user-b", resp.Conversations[0].OtherUserId)
	assert.Equal(t, int64(2), resp.Conversations[0].UnreadCount)
	msgRepo.AssertExpectations(t)
}

func TestMarkConversationRead_Success(t *testing.T) {
	ctx := authCtx("user-a")
	msgRepo := &mockMessagesRepository{}
	notifRepo := &mockNotificationsRepository{}

	// Pre-set Redis key to 5 using the real testcontainers Redis
	redisKey := "unread:dm:user-a"
	err := testRedisClient.Set(context.Background(), redisKey, 5, 0).Err()
	require.NoError(t, err)
	defer testRedisClient.Del(context.Background(), redisKey) //nolint:errcheck

	msgRepo.On("MarkConversationRead", ctx, "user-a", "user-b").Return(int64(3), nil)

	svc := service.NewMessagingServer(msgRepo, notifRepo, testRedisClient, zap.NewNop())
	resp, err := svc.MarkConversationRead(ctx, &messagingv1.MarkConversationReadRequest{
		OtherUserId: "user-b",
	})

	require.NoError(t, err)
	assert.Equal(t, int64(3), resp.MessagesMarked)

	// Verify Redis counter decremented from 5 to 2
	val, err := testRedisClient.Get(context.Background(), redisKey).Result()
	require.NoError(t, err)
	assert.Equal(t, "2", val)

	msgRepo.AssertExpectations(t)
}

func TestGetUnreadDMCount_CacheMiss(t *testing.T) {
	ctx := authCtx("cache-miss-user-dm")
	msgRepo := &mockMessagesRepository{}
	notifRepo := &mockNotificationsRepository{}

	// Ensure key does not exist
	redisKey := "unread:dm:cache-miss-user-dm"
	testRedisClient.Del(context.Background(), redisKey) //nolint:errcheck

	msgRepo.On("CountUnreadMessages", ctx, "cache-miss-user-dm").Return(int64(7), nil)

	svc := service.NewMessagingServer(msgRepo, notifRepo, testRedisClient, zap.NewNop())
	resp, err := svc.GetUnreadDMCount(ctx, &messagingv1.GetUnreadDMCountRequest{})

	require.NoError(t, err)
	assert.Equal(t, int64(7), resp.Count)

	// Verify Redis key was seeded with count
	val, err := testRedisClient.Get(context.Background(), redisKey).Result()
	require.NoError(t, err)
	assert.Equal(t, "7", val)

	// Cleanup
	testRedisClient.Del(context.Background(), redisKey) //nolint:errcheck

	msgRepo.AssertExpectations(t)
}
