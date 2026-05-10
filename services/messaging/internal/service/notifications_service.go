// Package service provides gRPC service implementations for the messaging service.
package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	messagingv1 "github.com/dthoesen/reddit-clone/gen/go/messaging/v1"
	"github.com/dthoesen/reddit-clone/services/messaging/internal/repository"
)

// NotificationsServer implements the NotificationsService gRPC interface.
type NotificationsServer struct {
	messagingv1.UnimplementedNotificationsServiceServer
	notifRepo repository.NotificationsRepository
	rdb       *redis.Client
	logger    *zap.Logger
}

// NewNotificationsServer creates a new NotificationsServer.
func NewNotificationsServer(
	notifRepo repository.NotificationsRepository,
	rdb *redis.Client,
	logger *zap.Logger,
) *NotificationsServer {
	return &NotificationsServer{notifRepo: notifRepo, rdb: rdb, logger: logger}
}

// ListNotifications returns paginated notifications for the authenticated user.
// Supports NOTF-01/02/03 read path. Newest notifications are returned first.
// An empty cursor returns the first page; pass the next_cursor from a previous
// response to page forward.
func (s *NotificationsServer) ListNotifications(ctx context.Context, req *messagingv1.ListNotificationsRequest) (*messagingv1.ListNotificationsResponse, error) {
	userID, err := extractUserID(ctx)
	if err != nil {
		return nil, err
	}

	limit := int(req.GetLimit())
	if limit <= 0 || limit > 50 {
		limit = 20
	}

	notifications, err := s.notifRepo.ListNotifications(ctx, userID, limit, req.GetCursor())
	if err != nil {
		s.logger.Error("list notifications failed", zap.String("user_id", userID), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to list notifications")
	}

	protoNotifs := make([]*messagingv1.Notification, 0, len(notifications))
	for _, n := range notifications {
		protoNotifs = append(protoNotifs, notificationToProto(n))
	}

	// Cursor-based pagination: if we got a full page, include the cursor for the next page.
	var nextCursor string
	if len(notifications) == limit {
		nextCursor = notifications[len(notifications)-1].CreatedAt.Format("2006-01-02T15:04:05.999999999Z07:00")
	}

	return &messagingv1.ListNotificationsResponse{
		Notifications: protoNotifs,
		NextCursor:    nextCursor,
	}, nil
}

// MarkNotificationRead marks a single notification as read and decrements the
// Redis unread counter for the authenticated user.
//
// T-06-09: The repository UPDATE is scoped to user_id = extractUserID(ctx) —
// a user cannot mark another user's notifications as read.
//
// The Redis DECR uses a Lua script to clamp the counter to 0, preventing the
// counter from going negative if the key is stale or missing.
func (s *NotificationsServer) MarkNotificationRead(ctx context.Context, req *messagingv1.MarkNotificationReadRequest) (*messagingv1.MarkNotificationReadResponse, error) {
	userID, err := extractUserID(ctx)
	if err != nil {
		return nil, err
	}

	if req.GetNotificationId() == "" {
		return nil, status.Error(codes.InvalidArgument, "notification_id is required")
	}

	if err := s.notifRepo.MarkNotificationRead(ctx, req.GetNotificationId(), userID); err != nil {
		if errors.Is(err, repository.ErrNotificationNotFound) {
			return nil, status.Error(codes.NotFound, "notification not found")
		}
		s.logger.Error("mark notification read failed",
			zap.String("notification_id", req.GetNotificationId()),
			zap.String("user_id", userID),
			zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to mark notification read")
	}

	// DECR Redis unread notification counter, clamped to 0 to prevent negative values.
	key := fmt.Sprintf("unread:notif:%s", userID)
	const luaDecr = `
        local v = redis.call("DECR", KEYS[1])
        if v < 0 then
            redis.call("SET", KEYS[1], 0)
            return 0
        end
        return v`
	if _, err := s.rdb.Eval(ctx, luaDecr, []string{key}).Result(); err != nil {
		s.logger.Warn("redis DECR failed for notification counter",
			zap.String("user_id", userID), zap.Error(err))
	}

	return &messagingv1.MarkNotificationReadResponse{}, nil
}

// GetUnreadNotificationCount returns the count of unread notifications for the
// authenticated user. Reads from Redis first; falls back to the DB on cache miss
// and seeds the cache for subsequent requests (NOTF-04).
func (s *NotificationsServer) GetUnreadNotificationCount(ctx context.Context, req *messagingv1.GetUnreadNotificationCountRequest) (*messagingv1.GetUnreadNotificationCountResponse, error) {
	userID, err := extractUserID(ctx)
	if err != nil {
		return nil, err
	}

	key := fmt.Sprintf("unread:notif:%s", userID)
	val, err := s.rdb.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		// Cache miss — seed from DB.
		count, dbErr := s.notifRepo.CountUnreadNotifications(ctx, userID)
		if dbErr != nil {
			s.logger.Error("count unread notifications failed",
				zap.String("user_id", userID), zap.Error(dbErr))
			return nil, status.Error(codes.Internal, "failed to count unread notifications")
		}
		// Seed the cache with no TTL; the counter is maintained by INCR/DECR.
		s.rdb.Set(ctx, key, count, 0) //nolint:errcheck
		return &messagingv1.GetUnreadNotificationCountResponse{Count: count}, nil
	}
	if err != nil {
		s.logger.Error("redis GET failed for notification counter",
			zap.String("user_id", userID), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to get unread notification count")
	}

	count, _ := strconv.ParseInt(val, 10, 64)
	return &messagingv1.GetUnreadNotificationCountResponse{Count: count}, nil
}

// notificationToProto converts a domain Notification to its protobuf representation.
func notificationToProto(n *repository.Notification) *messagingv1.Notification {
	proto := &messagingv1.Notification{
		Id:            n.ID,
		ActorId:       n.ActorID,
		Type:          n.Type,
		ReferenceId:   n.ReferenceID,
		ReferenceType: n.ReferenceType,
		CreatedAt:     timestamppb.New(n.CreatedAt),
	}
	if n.ReadAt != nil {
		proto.ReadAt = timestamppb.New(*n.ReadAt)
	}
	return proto
}
