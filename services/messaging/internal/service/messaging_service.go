// Package service provides gRPC service implementations for the messaging service.
package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	messagingv1 "github.com/dthoesen/reddit-clone/gen/go/messaging/v1"
	"github.com/dthoesen/reddit-clone/services/messaging/internal/repository"
)

// MessagingServer implements the gRPC MessagingServiceServer interface.
// It handles all 6 DM RPCs: SendMessage, ListInbox, GetConversation,
// ListSentMessages, MarkConversationRead, and GetUnreadDMCount.
type MessagingServer struct {
	messagingv1.UnimplementedMessagingServiceServer
	msgRepo   repository.MessagesRepository
	notifRepo repository.NotificationsRepository
	rdb       *redis.Client
	logger    *zap.Logger
	validate  *validator.Validate
}

// NewMessagingServer constructs a MessagingServer with all dependencies injected.
func NewMessagingServer(
	msgRepo repository.MessagesRepository,
	notifRepo repository.NotificationsRepository,
	rdb *redis.Client,
	logger *zap.Logger,
) *MessagingServer {
	return &MessagingServer{
		msgRepo:   msgRepo,
		notifRepo: notifRepo,
		rdb:       rdb,
		logger:    logger,
		validate:  validator.New(),
	}
}

// sendMessageInput holds validated fields for a SendMessage request.
type sendMessageInput struct {
	RecipientID string `validate:"required"`
	Body        string `validate:"required,max=5000"`
}

// SendMessage creates a conversation (deduped) + message, increments Redis DM
// unread counter for the recipient, and creates an inline DM notification (NOTF-03).
// T-06-06: body is validated with max=5000 before reaching DB CHECK constraint.
// T-06-07: self-message is rejected with InvalidArgument.
func (s *MessagingServer) SendMessage(ctx context.Context, req *messagingv1.SendMessageRequest) (*messagingv1.SendMessageResponse, error) {
	userID, err := extractUserID(ctx)
	if err != nil {
		return nil, err
	}

	inp := sendMessageInput{
		RecipientID: req.GetRecipientId(),
		Body:        req.GetBody(),
	}
	if err := s.validate.Struct(inp); err != nil {
		s.logger.Warn("send message validation failed", zap.String("user_id", userID), zap.Error(err))
		return nil, status.Errorf(codes.InvalidArgument, "invalid input: %v", err)
	}

	// T-06-07: reject self-messages
	if inp.RecipientID == userID {
		return nil, status.Error(codes.InvalidArgument, "cannot send a message to yourself")
	}

	msg, err := s.msgRepo.UpsertConversationAndInsertMessage(ctx, userID, inp.RecipientID, inp.Body)
	if err != nil {
		s.logger.Error("UpsertConversationAndInsertMessage failed",
			zap.String("sender_id", userID),
			zap.String("recipient_id", inp.RecipientID),
			zap.Error(err),
		)
		return nil, status.Error(codes.Internal, "failed to send message")
	}

	// Fire-and-forget: increment recipient's unread DM counter in Redis.
	// Errors are logged as warnings — a missed increment will be corrected on
	// next GetUnreadDMCount via DB fallback.
	dmKey := fmt.Sprintf("unread:dm:%s", inp.RecipientID)
	if err := s.rdb.Incr(ctx, dmKey).Err(); err != nil {
		s.logger.Warn("failed to increment Redis DM counter",
			zap.String("key", dmKey),
			zap.Error(err),
		)
	}

	// NOTF-03: create inline DM notification for recipient.
	if err := s.notifRepo.CreateNotification(ctx, inp.RecipientID, userID, "dm", msg.ID, "message"); err != nil {
		s.logger.Warn("failed to create DM notification",
			zap.String("recipient_id", inp.RecipientID),
			zap.String("message_id", msg.ID),
			zap.Error(err),
		)
	}

	// Fire-and-forget: increment recipient's unread notification counter in Redis.
	notifKey := fmt.Sprintf("unread:notif:%s", inp.RecipientID)
	if err := s.rdb.Incr(ctx, notifKey).Err(); err != nil {
		s.logger.Warn("failed to increment Redis notification counter",
			zap.String("key", notifKey),
			zap.Error(err),
		)
	}

	return &messagingv1.SendMessageResponse{Message: messageToProto(msg)}, nil
}

// ListInbox returns the authenticated user's conversations ordered by
// last_message_at DESC with unread counts and last message preview.
// T-06-04: all queries are scoped to the authenticated userID.
func (s *MessagingServer) ListInbox(ctx context.Context, req *messagingv1.ListInboxRequest) (*messagingv1.ListInboxResponse, error) {
	userID, err := extractUserID(ctx)
	if err != nil {
		return nil, err
	}

	limit := int(req.GetLimit())
	if limit <= 0 || limit > 50 {
		limit = 20
	}

	summaries, err := s.msgRepo.ListInbox(ctx, userID, limit, req.GetCursor())
	if err != nil {
		s.logger.Error("ListInbox failed", zap.String("user_id", userID), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to list inbox")
	}

	convs := make([]*messagingv1.ConversationSummary, 0, len(summaries))
	for _, cs := range summaries {
		convs = append(convs, conversationToProto(cs))
	}

	// Compute next cursor from the last item's LastMessageAt (RFC3339Nano)
	var nextCursor string
	if len(summaries) == limit {
		nextCursor = summaries[len(summaries)-1].LastMessageAt.Format(time.RFC3339Nano)
	}

	return &messagingv1.ListInboxResponse{
		Conversations: convs,
		NextCursor:    nextCursor,
	}, nil
}

// GetConversation returns paginated messages in the conversation between the
// authenticated user and another user.
func (s *MessagingServer) GetConversation(ctx context.Context, req *messagingv1.GetConversationRequest) (*messagingv1.GetConversationResponse, error) {
	userID, err := extractUserID(ctx)
	if err != nil {
		return nil, err
	}

	if req.GetOtherUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "other_user_id is required")
	}

	limit := int(req.GetLimit())
	if limit <= 0 || limit > 50 {
		limit = 20
	}

	msgs, err := s.msgRepo.GetConversation(ctx, userID, req.GetOtherUserId(), limit, req.GetCursor())
	if err != nil {
		if errors.Is(err, repository.ErrConversationNotFound) {
			return &messagingv1.GetConversationResponse{}, nil
		}
		s.logger.Error("GetConversation failed", zap.String("user_id", userID), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to get conversation")
	}

	protoMsgs := make([]*messagingv1.Message, 0, len(msgs))
	for _, m := range msgs {
		protoMsgs = append(protoMsgs, messageToProto(m))
	}

	var nextCursor string
	if len(msgs) == limit {
		nextCursor = msgs[len(msgs)-1].CreatedAt.Format(time.RFC3339Nano)
	}

	return &messagingv1.GetConversationResponse{
		Messages:   protoMsgs,
		NextCursor: nextCursor,
	}, nil
}

// ListSentMessages returns messages sent by the authenticated user, ordered by
// created_at DESC.
func (s *MessagingServer) ListSentMessages(ctx context.Context, req *messagingv1.ListSentMessagesRequest) (*messagingv1.ListSentMessagesResponse, error) {
	userID, err := extractUserID(ctx)
	if err != nil {
		return nil, err
	}

	limit := int(req.GetLimit())
	if limit <= 0 || limit > 50 {
		limit = 20
	}

	msgs, err := s.msgRepo.ListSentMessages(ctx, userID, limit, req.GetCursor())
	if err != nil {
		s.logger.Error("ListSentMessages failed", zap.String("user_id", userID), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to list sent messages")
	}

	protoMsgs := make([]*messagingv1.Message, 0, len(msgs))
	for _, m := range msgs {
		protoMsgs = append(protoMsgs, messageToProto(m))
	}

	var nextCursor string
	if len(msgs) == limit {
		nextCursor = msgs[len(msgs)-1].CreatedAt.Format(time.RFC3339Nano)
	}

	return &messagingv1.ListSentMessagesResponse{
		Messages:   protoMsgs,
		NextCursor: nextCursor,
	}, nil
}

// luaMultiDecr atomically decrements a Redis key by ARGV[1], clamping to 0.
// This prevents the unread counter from going negative when marking messages read.
// T-06-05: Lua script ensures atomic clamp-to-zero guard.
const luaMultiDecr = `
local v = redis.call("DECRBY", KEYS[1], ARGV[1])
if v < 0 then
    redis.call("SET", KEYS[1], 0)
    return 0
end
return v`

// MarkConversationRead marks all unread messages in the conversation as read and
// decrements the Redis DM counter by the number of messages marked (clamped to 0).
// T-06-05: UPDATE WHERE sender_id != $userID ensures only the recipient marks as read.
func (s *MessagingServer) MarkConversationRead(ctx context.Context, req *messagingv1.MarkConversationReadRequest) (*messagingv1.MarkConversationReadResponse, error) {
	userID, err := extractUserID(ctx)
	if err != nil {
		return nil, err
	}

	if req.GetOtherUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "other_user_id is required")
	}

	markedCount, err := s.msgRepo.MarkConversationRead(ctx, userID, req.GetOtherUserId())
	if err != nil {
		s.logger.Error("MarkConversationRead failed", zap.String("user_id", userID), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to mark conversation as read")
	}

	// Decrement Redis DM counter by markedCount (Lua script clamps to 0).
	if markedCount > 0 {
		key := fmt.Sprintf("unread:dm:%s", userID)
		if err := s.rdb.Eval(ctx, luaMultiDecr, []string{key}, markedCount).Err(); err != nil {
			s.logger.Warn("failed to decrement Redis DM counter via Lua",
				zap.String("key", key),
				zap.Int64("decr_by", markedCount),
				zap.Error(err),
			)
		}
	}

	return &messagingv1.MarkConversationReadResponse{
		MessagesMarked: markedCount,
	}, nil
}

// GetUnreadDMCount returns the unread DM count for the authenticated user.
// Reads from Redis (GET unread:dm:{userID}). On cache miss (redis.Nil), falls back
// to a DB COUNT query and re-populates the Redis key.
func (s *MessagingServer) GetUnreadDMCount(ctx context.Context, _ *messagingv1.GetUnreadDMCountRequest) (*messagingv1.GetUnreadDMCountResponse, error) {
	userID, err := extractUserID(ctx)
	if err != nil {
		return nil, err
	}

	key := fmt.Sprintf("unread:dm:%s", userID)

	// Try Redis first
	val, err := s.rdb.Get(ctx, key).Result()
	if err == nil {
		// Cache hit
		count, parseErr := strconv.ParseInt(val, 10, 64)
		if parseErr != nil {
			s.logger.Warn("failed to parse Redis DM count, falling back to DB",
				zap.String("key", key),
				zap.String("value", val),
				zap.Error(parseErr),
			)
		} else {
			return &messagingv1.GetUnreadDMCountResponse{Count: count}, nil
		}
	} else if !errors.Is(err, redis.Nil) {
		// Redis error (not a cache miss) — fall through to DB
		s.logger.Warn("Redis error on GetUnreadDMCount, falling back to DB",
			zap.String("key", key),
			zap.Error(err),
		)
	}

	// Cache miss or Redis error — fall back to DB
	count, err := s.msgRepo.CountUnreadMessages(ctx, userID)
	if err != nil {
		s.logger.Error("CountUnreadMessages failed", zap.String("user_id", userID), zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to get unread DM count")
	}

	// Re-populate Redis (no expiry — counter stays until explicitly decremented)
	if setErr := s.rdb.Set(ctx, key, count, 0).Err(); setErr != nil {
		s.logger.Warn("failed to set Redis DM count after DB fallback",
			zap.String("key", key),
			zap.Error(setErr),
		)
	}

	return &messagingv1.GetUnreadDMCountResponse{Count: count}, nil
}

// messageToProto converts a repository.Message to its proto representation.
// read_at is nil-safe — a nil time.Time pointer maps to a nil proto Timestamp.
func messageToProto(m *repository.Message) *messagingv1.Message {
	if m == nil {
		return nil
	}

	pm := &messagingv1.Message{
		Id:             m.ID,
		ConversationId: m.ConversationID,
		SenderId:       m.SenderID,
		Body:           m.Body,
		CreatedAt:      timestamppb.New(m.CreatedAt),
	}

	if m.ReadAt != nil {
		pm.ReadAt = timestamppb.New(*m.ReadAt)
	}

	return pm
}

// conversationToProto converts a repository.ConversationSummary to its proto representation.
func conversationToProto(cs *repository.ConversationSummary) *messagingv1.ConversationSummary {
	if cs == nil {
		return nil
	}

	return &messagingv1.ConversationSummary{
		ConversationId: cs.ConversationID,
		OtherUserId:    cs.OtherUserID,
		LastMessage:    messageToProto(cs.LastMessage),
		UnreadCount:    cs.UnreadCount,
		LastMessageAt:  timestamppb.New(cs.LastMessageAt),
	}
}
