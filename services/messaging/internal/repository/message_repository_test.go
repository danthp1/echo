//go:build integration

package repository_test

import (
	"context"
	"log"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/dthoesen/reddit-clone/services/messaging/internal/migrate"
	"github.com/dthoesen/reddit-clone/services/messaging/internal/repository"
)

// testPool is the shared pgxpool used across all integration tests.
// Initialized in TestMain and closed after all tests complete.
var testPool *pgxpool.Pool

// TestMain starts a PostgreSQL testcontainer, runs all messaging migrations, and
// initializes the shared testPool. The integration build tag ensures this only
// runs with -tags=integration.
func TestMain(m *testing.M) {
	ctx := context.Background()

	pgContainer, err := postgres.Run(ctx,
		"postgres:17-bookworm",
		postgres.WithDatabase("messaging_test_db"),
		postgres.WithUsername("test"),
		postgres.WithPassword("test"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		log.Fatalf("failed to start postgres container: %v", err)
	}
	defer func() {
		if err := testcontainers.TerminateContainer(pgContainer); err != nil {
			log.Printf("failed to terminate container: %v", err)
		}
	}()

	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		log.Fatalf("failed to get connection string: %v", err)
	}

	// RunMigrations expects pgx5:// scheme
	migrateURL := "pgx5" + connStr[len("postgres"):]
	if err := migrate.RunMigrations(migrateURL); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	testPool, err = pgxpool.New(ctx, connStr)
	if err != nil {
		log.Fatalf("failed to create pgxpool: %v", err)
	}
	defer testPool.Close()

	os.Exit(m.Run())
}

// ─── Message Repository Tests ─────────────────────────────────────────────────

func TestUpsertConversationAndInsertMessage_NewConversation(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewPostgresMessagesRepository(testPool)

	userA := "a0000000-0000-0000-0000-000000000001"
	userB := "b0000000-0000-0000-0000-000000000001"

	msg, err := repo.UpsertConversationAndInsertMessage(ctx, userA, userB, "Hello B!")
	require.NoError(t, err)
	require.NotNil(t, msg)
	assert.NotEmpty(t, msg.ID)
	assert.NotEmpty(t, msg.ConversationID)
	assert.Equal(t, userA, msg.SenderID)
	assert.Equal(t, "Hello B!", msg.Body)
	assert.False(t, msg.CreatedAt.IsZero())
	assert.Nil(t, msg.ReadAt)

	// Send in reverse direction — should reuse same conversation_id
	msg2, err := repo.UpsertConversationAndInsertMessage(ctx, userB, userA, "Hi A!")
	require.NoError(t, err)
	assert.Equal(t, msg.ConversationID, msg2.ConversationID, "reverse message should reuse same conversation")
}

func TestUpsertConversationAndInsertMessage_ExistingConversation(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewPostgresMessagesRepository(testPool)

	userA := "a0000000-0000-0000-0000-000000000002"
	userB := "b0000000-0000-0000-0000-000000000002"

	msg1, err := repo.UpsertConversationAndInsertMessage(ctx, userA, userB, "First message")
	require.NoError(t, err)

	// Small sleep to ensure different created_at timestamps
	time.Sleep(5 * time.Millisecond)

	msg2, err := repo.UpsertConversationAndInsertMessage(ctx, userA, userB, "Second message")
	require.NoError(t, err)

	assert.Equal(t, msg1.ConversationID, msg2.ConversationID, "second message should use same conversation")
	assert.True(t, msg2.CreatedAt.After(msg1.CreatedAt) || msg2.CreatedAt.Equal(msg1.CreatedAt),
		"second message created_at should be >= first")
}

func TestListInbox_ReturnsConversationsWithUnreadCount(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewPostgresMessagesRepository(testPool)

	userA := "a0000000-0000-0000-0000-000000000003"
	userB := "b0000000-0000-0000-0000-000000000003"
	userC := "c0000000-0000-0000-0000-000000000003"

	// B sends 2 messages to A (unread for A)
	_, err := repo.UpsertConversationAndInsertMessage(ctx, userB, userA, "Hey A from B!")
	require.NoError(t, err)
	_, err = repo.UpsertConversationAndInsertMessage(ctx, userB, userA, "Another from B!")
	require.NoError(t, err)

	// A sends 1 message to C (C has unread)
	_, err = repo.UpsertConversationAndInsertMessage(ctx, userA, userC, "Hey C from A!")
	require.NoError(t, err)

	summaries, err := repo.ListInbox(ctx, userA, 20, "")
	require.NoError(t, err)

	// A should have 2 conversations
	require.Len(t, summaries, 2)

	// Find conversation with B — should have 2 unread for A
	var convWithB *repository.ConversationSummary
	for _, s := range summaries {
		if s.OtherUserID == userB {
			convWithB = s
			break
		}
	}
	require.NotNil(t, convWithB, "should have conversation with user B")
	assert.Equal(t, int64(2), convWithB.UnreadCount, "A has 2 unread messages from B")
	assert.NotNil(t, convWithB.LastMessage)
}

func TestGetConversation_ReturnsPaginatedMessages(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewPostgresMessagesRepository(testPool)

	userA := "a0000000-0000-0000-0000-000000000004"
	userB := "b0000000-0000-0000-0000-000000000004"

	// Insert 5 messages
	for i := 0; i < 5; i++ {
		_, err := repo.UpsertConversationAndInsertMessage(ctx, userA, userB, "message")
		require.NoError(t, err)
		time.Sleep(2 * time.Millisecond)
	}

	// Get first page (limit 3) — returns newest first
	msgs, err := repo.GetConversation(ctx, userA, userB, 3, "")
	require.NoError(t, err)
	assert.Len(t, msgs, 3)

	// Use last message's created_at as cursor for next page
	cursor := msgs[len(msgs)-1].CreatedAt.Format(time.RFC3339Nano)
	msgs2, err := repo.GetConversation(ctx, userA, userB, 3, cursor)
	require.NoError(t, err)
	assert.Len(t, msgs2, 2, "second page should have remaining 2 messages")
}

func TestMarkConversationRead_MarksUnreadMessages(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewPostgresMessagesRepository(testPool)

	userA := "a0000000-0000-0000-0000-000000000005"
	userB := "b0000000-0000-0000-0000-000000000005"

	// A sends 3 messages to B
	for i := 0; i < 3; i++ {
		_, err := repo.UpsertConversationAndInsertMessage(ctx, userA, userB, "msg from A")
		require.NoError(t, err)
	}

	// B marks all as read
	marked, err := repo.MarkConversationRead(ctx, userB, userA)
	require.NoError(t, err)
	assert.Equal(t, int64(3), marked)

	// B's inbox should now show 0 unread for this conversation
	summaries, err := repo.ListInbox(ctx, userB, 20, "")
	require.NoError(t, err)
	var convWithA *repository.ConversationSummary
	for _, s := range summaries {
		if s.OtherUserID == userA {
			convWithA = s
			break
		}
	}
	require.NotNil(t, convWithA)
	assert.Equal(t, int64(0), convWithA.UnreadCount)
}

func TestCountUnreadMessages(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewPostgresMessagesRepository(testPool)

	userA := "a0000000-0000-0000-0000-000000000006"
	userB := "b0000000-0000-0000-0000-000000000006"
	userC := "c0000000-0000-0000-0000-000000000006"

	// B sends 2 messages to A
	_, err := repo.UpsertConversationAndInsertMessage(ctx, userB, userA, "msg1")
	require.NoError(t, err)
	_, err = repo.UpsertConversationAndInsertMessage(ctx, userB, userA, "msg2")
	require.NoError(t, err)

	// C sends 1 message to A
	_, err = repo.UpsertConversationAndInsertMessage(ctx, userC, userA, "from C")
	require.NoError(t, err)

	count, err := repo.CountUnreadMessages(ctx, userA)
	require.NoError(t, err)
	assert.Equal(t, int64(3), count)
}
