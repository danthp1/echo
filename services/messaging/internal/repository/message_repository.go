// Package repository provides PostgreSQL-backed data access for the messaging service.
package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrMessageNotFound is returned when no message matches the query.
var ErrMessageNotFound = errors.New("message not found")

// ErrConversationNotFound is returned when no conversation matches the query.
var ErrConversationNotFound = errors.New("conversation not found")

// Message represents a row in the messages table.
type Message struct {
	ID             string
	ConversationID string
	SenderID       string
	Body           string
	ReadAt         *time.Time
	CreatedAt      time.Time
}

// ConversationSummary represents a conversation with its last message and unread count.
type ConversationSummary struct {
	ConversationID string
	OtherUserID    string
	LastMessage    *Message
	UnreadCount    int64
	LastMessageAt  time.Time
}

// MessagesRepository defines the persistence operations for conversations and messages.
type MessagesRepository interface {
	// UpsertConversationAndInsertMessage deduplicates the conversation between
	// senderID and recipientID using canonical LEAST/GREATEST ordering, then inserts
	// the message. Returns the newly created message.
	UpsertConversationAndInsertMessage(ctx context.Context, senderID, recipientID, body string) (*Message, error)

	// ListInbox returns conversations for userID ordered by last_message_at DESC.
	// cursor is a RFC3339Nano timestamp (empty = first page). limit defaults to 20 if 0.
	ListInbox(ctx context.Context, userID string, limit int, cursor string) ([]*ConversationSummary, error)

	// ListSentMessages returns messages sent by senderID ordered by created_at DESC.
	// cursor is a RFC3339Nano timestamp (empty = first page).
	ListSentMessages(ctx context.Context, senderID string, limit int, cursor string) ([]*Message, error)

	// GetConversation returns messages in the conversation between userID and otherUserID,
	// ordered by created_at DESC. cursor is a RFC3339Nano timestamp.
	GetConversation(ctx context.Context, userID, otherUserID string, limit int, cursor string) ([]*Message, error)

	// MarkConversationRead marks all unread messages sent by otherUserID in the
	// conversation with userID as read. Returns the number of rows updated.
	MarkConversationRead(ctx context.Context, userID, otherUserID string) (int64, error)

	// CountUnreadMessages returns the total count of unread messages for userID
	// across all conversations. Used as DB fallback when Redis cache misses.
	CountUnreadMessages(ctx context.Context, userID string) (int64, error)
}

// postgresMessagesRepository is the PostgreSQL implementation of MessagesRepository.
type postgresMessagesRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresMessagesRepository creates a new PostgreSQL-backed MessagesRepository.
func NewPostgresMessagesRepository(pool *pgxpool.Pool) MessagesRepository {
	return &postgresMessagesRepository{pool: pool}
}

// UpsertConversationAndInsertMessage uses a transaction to:
//  1. Upsert the conversation row using LEAST/GREATEST canonical ordering to
//     deduplicate (participant_a_id < participant_b_id enforced by chk_ordering).
//  2. Insert the message.
//
// T-06-04: both operations are scoped to the authenticated senderID.
func (r *postgresMessagesRepository) UpsertConversationAndInsertMessage(
	ctx context.Context,
	senderID, recipientID, body string,
) (*Message, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	// Upsert conversation — LEAST/GREATEST ensures participant_a_id < participant_b_id
	// which satisfies the CHECK (participant_a_id < participant_b_id) constraint.
	const upsertConv = `
		INSERT INTO conversations (participant_a_id, participant_b_id, last_message_at)
		VALUES (LEAST($1::uuid, $2::uuid), GREATEST($1::uuid, $2::uuid), now())
		ON CONFLICT (participant_a_id, participant_b_id)
		DO UPDATE SET last_message_at = EXCLUDED.last_message_at
		RETURNING id`

	var convID string
	if err := tx.QueryRow(ctx, upsertConv, senderID, recipientID).Scan(&convID); err != nil {
		return nil, fmt.Errorf("upsert conversation: %w", err)
	}

	// Insert message
	const insertMsg = `
		INSERT INTO messages (conversation_id, sender_id, body)
		VALUES ($1, $2, $3)
		RETURNING id, conversation_id, sender_id, body, read_at, created_at`

	msg := &Message{}
	if err := tx.QueryRow(ctx, insertMsg, convID, senderID, body).Scan(
		&msg.ID,
		&msg.ConversationID,
		&msg.SenderID,
		&msg.Body,
		&msg.ReadAt,
		&msg.CreatedAt,
	); err != nil {
		return nil, fmt.Errorf("insert message: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}

	return msg, nil
}

// ListInbox returns ConversationSummary rows for all conversations involving userID,
// ordered by last_message_at DESC. Uses a lateral subquery to fetch the latest message
// per conversation efficiently.
// T-06-04: queries always filtered by authenticated userID.
func (r *postgresMessagesRepository) ListInbox(
	ctx context.Context,
	userID string,
	limit int,
	cursor string,
) ([]*ConversationSummary, error) {
	if limit <= 0 {
		limit = 20
	}

	var (
		rows pgx.Rows
		err  error
	)

	const baseQuery = `
		SELECT
			c.id,
			CASE WHEN c.participant_a_id = $1::uuid THEN c.participant_b_id ELSE c.participant_a_id END AS other_user_id,
			lm.id,
			lm.conversation_id,
			lm.sender_id,
			lm.body,
			lm.read_at,
			lm.created_at,
			(SELECT COUNT(*) FROM messages WHERE conversation_id = c.id AND sender_id != $1::uuid AND read_at IS NULL) AS unread_count,
			c.last_message_at
		FROM conversations c
		LEFT JOIN LATERAL (
			SELECT id, conversation_id, sender_id, body, read_at, created_at
			FROM messages
			WHERE conversation_id = c.id
			ORDER BY created_at DESC
			LIMIT 1
		) lm ON true
		WHERE (c.participant_a_id = $1::uuid OR c.participant_b_id = $1::uuid)`

	if cursor == "" {
		rows, err = r.pool.Query(ctx,
			baseQuery+` ORDER BY c.last_message_at DESC LIMIT $2`,
			userID, limit,
		)
	} else {
		rows, err = r.pool.Query(ctx,
			baseQuery+` AND c.last_message_at < $2::timestamptz ORDER BY c.last_message_at DESC LIMIT $3`,
			userID, cursor, limit,
		)
	}
	if err != nil {
		return nil, fmt.Errorf("list inbox query: %w", err)
	}
	defer rows.Close()

	var summaries []*ConversationSummary
	for rows.Next() {
		cs := &ConversationSummary{}
		var lastMsg Message
		var lastMsgID *string
		var lastMsgConvID, lastMsgSenderID, lastMsgBody *string
		var lastMsgReadAt *time.Time
		var lastMsgCreatedAt *time.Time

		if err := rows.Scan(
			&cs.ConversationID,
			&cs.OtherUserID,
			&lastMsgID,
			&lastMsgConvID,
			&lastMsgSenderID,
			&lastMsgBody,
			&lastMsgReadAt,
			&lastMsgCreatedAt,
			&cs.UnreadCount,
			&cs.LastMessageAt,
		); err != nil {
			return nil, fmt.Errorf("list inbox scan: %w", err)
		}

		if lastMsgID != nil {
			lastMsg.ID = *lastMsgID
			lastMsg.ConversationID = *lastMsgConvID
			lastMsg.SenderID = *lastMsgSenderID
			lastMsg.Body = *lastMsgBody
			lastMsg.ReadAt = lastMsgReadAt
			lastMsg.CreatedAt = *lastMsgCreatedAt
			cs.LastMessage = &lastMsg
		}

		summaries = append(summaries, cs)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list inbox rows: %w", err)
	}

	return summaries, nil
}

// ListSentMessages returns messages sent by senderID ordered by created_at DESC.
func (r *postgresMessagesRepository) ListSentMessages(
	ctx context.Context,
	senderID string,
	limit int,
	cursor string,
) ([]*Message, error) {
	if limit <= 0 {
		limit = 20
	}

	var (
		rows pgx.Rows
		err  error
	)

	const baseQuery = `
		SELECT id, conversation_id, sender_id, body, read_at, created_at
		FROM messages
		WHERE sender_id = $1::uuid`

	if cursor == "" {
		rows, err = r.pool.Query(ctx,
			baseQuery+` ORDER BY created_at DESC LIMIT $2`,
			senderID, limit,
		)
	} else {
		rows, err = r.pool.Query(ctx,
			baseQuery+` AND created_at < $2::timestamptz ORDER BY created_at DESC LIMIT $3`,
			senderID, cursor, limit,
		)
	}
	if err != nil {
		return nil, fmt.Errorf("list sent messages query: %w", err)
	}
	defer rows.Close()

	return scanMessages(rows)
}

// GetConversation returns paginated messages in the conversation between userID and
// otherUserID, ordered by created_at DESC.
// T-06-04: conversation lookup uses LEAST/GREATEST to scope to authenticated userID.
func (r *postgresMessagesRepository) GetConversation(
	ctx context.Context,
	userID, otherUserID string,
	limit int,
	cursor string,
) ([]*Message, error) {
	if limit <= 0 {
		limit = 20
	}

	// Find the conversation ID for this pair
	var convID string
	const convQuery = `
		SELECT id FROM conversations
		WHERE participant_a_id = LEAST($1::uuid, $2::uuid)
		  AND participant_b_id = GREATEST($1::uuid, $2::uuid)`

	if err := r.pool.QueryRow(ctx, convQuery, userID, otherUserID).Scan(&convID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrConversationNotFound
		}
		return nil, fmt.Errorf("get conversation id: %w", err)
	}

	var (
		rows pgx.Rows
		err  error
	)

	const baseQuery = `
		SELECT id, conversation_id, sender_id, body, read_at, created_at
		FROM messages
		WHERE conversation_id = $1::uuid`

	if cursor == "" {
		rows, err = r.pool.Query(ctx,
			baseQuery+` ORDER BY created_at DESC LIMIT $2`,
			convID, limit,
		)
	} else {
		rows, err = r.pool.Query(ctx,
			baseQuery+` AND created_at < $2::timestamptz ORDER BY created_at DESC LIMIT $3`,
			convID, cursor, limit,
		)
	}
	if err != nil {
		return nil, fmt.Errorf("get conversation messages query: %w", err)
	}
	defer rows.Close()

	return scanMessages(rows)
}

// MarkConversationRead updates all unread messages in the conversation between
// userID and otherUserID where the sender is not userID (i.e., messages sent by
// otherUserID that userID has not yet read).
// T-06-05: UPDATE WHERE sender_id != $userID ensures only the recipient can mark read.
// Returns the number of messages updated (used to decrement Redis counter).
func (r *postgresMessagesRepository) MarkConversationRead(
	ctx context.Context,
	userID, otherUserID string,
) (int64, error) {
	// Find conversation ID
	var convID string
	const convQuery = `
		SELECT id FROM conversations
		WHERE participant_a_id = LEAST($1::uuid, $2::uuid)
		  AND participant_b_id = GREATEST($1::uuid, $2::uuid)`

	if err := r.pool.QueryRow(ctx, convQuery, userID, otherUserID).Scan(&convID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, nil // No conversation yet, nothing to mark
		}
		return 0, fmt.Errorf("get conversation id for mark read: %w", err)
	}

	// Mark unread messages sent by the other user as read
	const updateQuery = `
		UPDATE messages
		SET read_at = now()
		WHERE conversation_id = $1::uuid
		  AND sender_id != $2::uuid
		  AND read_at IS NULL`

	tag, err := r.pool.Exec(ctx, updateQuery, convID, userID)
	if err != nil {
		return 0, fmt.Errorf("mark conversation read: %w", err)
	}

	return tag.RowsAffected(), nil
}

// CountUnreadMessages returns the total count of unread messages sent to userID
// across all conversations. Used as Redis cache fallback.
func (r *postgresMessagesRepository) CountUnreadMessages(
	ctx context.Context,
	userID string,
) (int64, error) {
	const query = `
		SELECT COUNT(*)
		FROM messages m
		JOIN conversations c ON m.conversation_id = c.id
		WHERE (c.participant_a_id = $1::uuid OR c.participant_b_id = $1::uuid)
		  AND m.sender_id != $1::uuid
		  AND m.read_at IS NULL`

	var count int64
	if err := r.pool.QueryRow(ctx, query, userID).Scan(&count); err != nil {
		return 0, fmt.Errorf("count unread messages: %w", err)
	}

	return count, nil
}

// scanMessages scans pgx.Rows into a slice of Message pointers.
func scanMessages(rows pgx.Rows) ([]*Message, error) {
	var msgs []*Message
	for rows.Next() {
		m := &Message{}
		if err := rows.Scan(
			&m.ID,
			&m.ConversationID,
			&m.SenderID,
			&m.Body,
			&m.ReadAt,
			&m.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan message: %w", err)
		}
		msgs = append(msgs, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("messages rows: %w", err)
	}
	return msgs, nil
}
