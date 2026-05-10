//go:build integration

package repository_test

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/dthoesen/reddit-clone/services/posts/internal/repository"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"io/fs"
)

// testPool is the shared pgxpool used across all integration tests.
// Initialized in TestMain and closed after all tests complete.
var testPool *pgxpool.Pool

// TestMain starts a PostgreSQL testcontainer, runs all migrations, and initializes
// the shared testPool. The integration build tag ensures this only runs with -tags=integration.
func TestMain(m *testing.M) {
	ctx := context.Background()

	pgContainer, err := postgres.Run(ctx,
		"postgres:17-bookworm",
		postgres.WithDatabase("posts_db"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("postgres"),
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

	// Locate migrations directory relative to this test file
	_, thisFile, _, _ := runtime.Caller(0)
	migrationsDir := filepath.Join(filepath.Dir(thisFile), "..", "..", "migrations")
	migrationsFS := os.DirFS(migrationsDir)

	// Run migrations via iofs + golang-migrate pgx/v5 driver
	d, err := iofs.New(migrationsFS.(fs.ReadDirFS), ".")
	if err != nil {
		log.Fatalf("failed to create migration source: %v", err)
	}
	// Convert postgres:// to pgx5:// for the pgx/v5 driver
	pgx5ConnStr := "pgx5" + connStr[len("postgres"):]
	migrator, err := migrate.NewWithSourceInstance("iofs", d, pgx5ConnStr)
	if err != nil {
		log.Fatalf("failed to create migrator: %v", err)
	}
	if err := migrator.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatalf("failed to run migrations: %v", err)
	}

	// Create pgxpool for tests (postgres:// scheme for pgxpool)
	testPool, err = pgxpool.New(ctx, connStr)
	if err != nil {
		log.Fatalf("failed to create pgxpool: %v", err)
	}
	defer testPool.Close()

	os.Exit(m.Run())
}

// uniqueName returns a name unique to the test to prevent cross-test constraint conflicts.
func uniqueName(t *testing.T, suffix string) string {
	t.Helper()
	// Use test name (sanitized) + suffix for uniqueness
	name := t.Name()
	if len(name) > 16 {
		name = name[:16]
	}
	return name + "_" + suffix
}

// TestCreateCommunity verifies COMM-01: creating a community returns a populated record
// with the creator set as member and moderator (COMM-05) in the same transaction.
func TestCreateCommunity(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewPostgresCommunityRepository(testPool)

	const creatorID = "11111111-1111-1111-1111-111111111111"
	name := uniqueName(t, "golang")
	slug := name

	community, err := repo.CreateCommunity(ctx, name, slug, "Go programming language", creatorID)
	require.NoError(t, err)
	require.NotNil(t, community)

	assert.NotEmpty(t, community.ID)
	assert.Equal(t, name, community.Name)
	assert.Equal(t, slug, community.Slug)
	assert.Equal(t, creatorID, community.CreatorID)
	assert.Equal(t, 1, community.MemberCount)

	// Verify creator is in community_members
	isMember, err := repo.IsMember(ctx, community.ID, creatorID)
	require.NoError(t, err)
	assert.True(t, isMember)

	// Verify creator is in community_moderators (COMM-05)
	var modExists bool
	err = testPool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM community_moderators WHERE community_id = $1 AND user_id = $2)`,
		community.ID, creatorID,
	).Scan(&modExists)
	require.NoError(t, err)
	assert.True(t, modExists, "creator should be assigned as moderator in the same transaction")
}

// TestCreateCommunityDuplicate verifies that creating two communities with the same name
// returns a unique constraint error.
func TestCreateCommunityDuplicate(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewPostgresCommunityRepository(testPool)

	const creatorID = "22222222-2222-2222-2222-222222222222"
	name := uniqueName(t, "dup")
	slug := name

	_, err := repo.CreateCommunity(ctx, name, slug, "first", creatorID)
	require.NoError(t, err)

	// Second create with the same name should fail with a unique constraint error
	_, err = repo.CreateCommunity(ctx, name, slug, "second", creatorID)
	require.Error(t, err)
	errStr := err.Error()
	assert.True(t,
		contains(errStr, "duplicate") || contains(errStr, "unique") || contains(errStr, "ERROR"),
		"expected unique constraint error, got: %s", errStr)
}

// TestGetCommunity verifies COMM-04: retrieving a community by slug returns all fields.
func TestGetCommunity(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewPostgresCommunityRepository(testPool)

	const creatorID = "33333333-3333-3333-3333-333333333333"
	name := uniqueName(t, "rust")
	slug := name
	const desc = "Rust programming language"

	created, err := repo.CreateCommunity(ctx, name, slug, desc, creatorID)
	require.NoError(t, err)

	fetched, err := repo.GetCommunity(ctx, slug)
	require.NoError(t, err)
	require.NotNil(t, fetched)

	assert.Equal(t, created.ID, fetched.ID)
	assert.Equal(t, name, fetched.Name)
	assert.Equal(t, slug, fetched.Slug)
	assert.Equal(t, desc, fetched.Description)
	assert.Equal(t, creatorID, fetched.CreatorID)
	assert.Equal(t, 1, fetched.MemberCount)
}

// TestGetCommunityNotFound verifies that GetCommunity with a non-existent slug
// returns ErrCommunityNotFound.
func TestGetCommunityNotFound(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewPostgresCommunityRepository(testPool)

	_, err := repo.GetCommunity(ctx, "this-community-does-not-exist-xyz")
	require.Error(t, err)
	assert.ErrorIs(t, err, repository.ErrCommunityNotFound)
}

// TestJoinCommunity verifies COMM-02: a different user can join a community and
// the member_count increases atomically.
func TestJoinCommunity(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewPostgresCommunityRepository(testPool)

	const creatorID = "44444444-4444-4444-4444-444444444444"
	const user2ID = "44444444-4444-4444-4444-444444444445"
	name := uniqueName(t, "python")
	slug := name

	community, err := repo.CreateCommunity(ctx, name, slug, "Python", creatorID)
	require.NoError(t, err)

	err = repo.JoinCommunity(ctx, community.ID, user2ID)
	require.NoError(t, err)

	fetched, err := repo.GetCommunity(ctx, slug)
	require.NoError(t, err)
	assert.Equal(t, 2, fetched.MemberCount)

	isMember, err := repo.IsMember(ctx, community.ID, user2ID)
	require.NoError(t, err)
	assert.True(t, isMember)
}

// TestJoinCommunityDuplicate verifies that joining a community twice returns ErrAlreadyMember.
func TestJoinCommunityDuplicate(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewPostgresCommunityRepository(testPool)

	const creatorID = "55555555-5555-5555-5555-555555555555"
	const user2ID = "55555555-5555-5555-5555-555555555556"
	name := uniqueName(t, "js")
	slug := name

	community, err := repo.CreateCommunity(ctx, name, slug, "JavaScript", creatorID)
	require.NoError(t, err)

	err = repo.JoinCommunity(ctx, community.ID, user2ID)
	require.NoError(t, err)

	// Second join should return ErrAlreadyMember
	err = repo.JoinCommunity(ctx, community.ID, user2ID)
	require.Error(t, err)
	assert.ErrorIs(t, err, repository.ErrAlreadyMember)
}

// TestLeaveCommunity verifies COMM-03: a member can leave a community and
// member_count decreases atomically.
func TestLeaveCommunity(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewPostgresCommunityRepository(testPool)

	const creatorID = "66666666-6666-6666-6666-666666666666"
	const user2ID = "66666666-6666-6666-6666-666666666667"
	name := uniqueName(t, "ts")
	slug := name

	community, err := repo.CreateCommunity(ctx, name, slug, "TypeScript", creatorID)
	require.NoError(t, err)

	err = repo.JoinCommunity(ctx, community.ID, user2ID)
	require.NoError(t, err)

	// Verify count is 2
	before, err := repo.GetCommunity(ctx, slug)
	require.NoError(t, err)
	assert.Equal(t, 2, before.MemberCount)

	// Leave
	err = repo.LeaveCommunity(ctx, community.ID, user2ID)
	require.NoError(t, err)

	// Verify count is 1 again
	after, err := repo.GetCommunity(ctx, slug)
	require.NoError(t, err)
	assert.Equal(t, 1, after.MemberCount)

	isMember, err := repo.IsMember(ctx, community.ID, user2ID)
	require.NoError(t, err)
	assert.False(t, isMember)
}

// TestLeaveCommunityNotMember verifies that leaving when not a member returns ErrNotMember.
func TestLeaveCommunityNotMember(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewPostgresCommunityRepository(testPool)

	const creatorID = "77777777-7777-7777-7777-777777777777"
	const nonMemberID = "77777777-7777-7777-7777-777777777778"
	name := uniqueName(t, "elixir")
	slug := name

	community, err := repo.CreateCommunity(ctx, name, slug, "Elixir", creatorID)
	require.NoError(t, err)

	err = repo.LeaveCommunity(ctx, community.ID, nonMemberID)
	require.Error(t, err)
	assert.ErrorIs(t, err, repository.ErrNotMember)
}

// TestIsMember verifies that IsMember returns true for the creator and false for a random user.
func TestIsMember(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewPostgresCommunityRepository(testPool)

	const creatorID = "88888888-8888-8888-8888-888888888888"
	const randomID = "88888888-8888-8888-8888-888888888889"
	name := uniqueName(t, "ruby")
	slug := name

	community, err := repo.CreateCommunity(ctx, name, slug, "Ruby", creatorID)
	require.NoError(t, err)

	// Creator should be a member
	isMember, err := repo.IsMember(ctx, community.ID, creatorID)
	require.NoError(t, err)
	assert.True(t, isMember)

	// Random user should not be a member
	isMember, err = repo.IsMember(ctx, community.ID, randomID)
	require.NoError(t, err)
	assert.False(t, isMember)
}

// ─── Phase 7 moderation stubs (Wave 0, RED state) ────────────────────────────
// These tests will pass once Task 2 implements the repository methods.

// TestIsModerator_ReturnsTrueForMod verifies that IsModerator returns true
// when the user is in the community_moderators table.
func TestIsModerator_ReturnsTrueForMod(t *testing.T) {
	t.Fatal("not implemented — waiting for IsModerator repository method")
}

// TestIsModerator_ReturnsFalseForNonMod verifies that IsModerator returns
// false for a user who is not in the community_moderators table.
func TestIsModerator_ReturnsFalseForNonMod(t *testing.T) {
	t.Fatal("not implemented — waiting for IsModerator repository method")
}

// TestBanUser_InsertsRow verifies that BanUser inserts a row into the
// community_bans table with the correct community_id, user_id, and banned_by.
func TestBanUser_InsertsRow(t *testing.T) {
	t.Fatal("not implemented — waiting for BanUser repository method")
}

// TestUnbanUser_DeletesRow verifies that UnbanUser deletes the matching row
// from community_bans, allowing the user to rejoin the community.
func TestUnbanUser_DeletesRow(t *testing.T) {
	t.Fatal("not implemented — waiting for UnbanUser repository method")
}

// TestUpdateCommunity_UpdatesDescription verifies that UpdateCommunity
// persists a new description for the community and returns the updated record.
func TestUpdateCommunity_UpdatesDescription(t *testing.T) {
	t.Fatal("not implemented — waiting for UpdateCommunity repository method")
}

// contains is a helper for case-insensitive substring check.
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr ||
		len(s) > 0 && len(substr) > 0 &&
			stringContains(s, substr))
}

func stringContains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
