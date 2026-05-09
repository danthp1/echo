// Package repository provides PostgreSQL-backed persistence for the posts service.
package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrCommunityNotFound is returned when no community matches the query.
var ErrCommunityNotFound = errors.New("community not found")

// ErrAlreadyMember is returned when a user attempts to join a community they already belong to.
var ErrAlreadyMember = errors.New("already a community member")

// ErrNotMember is returned when a user attempts to leave a community they are not in.
var ErrNotMember = errors.New("not a community member")

// Community represents a community record from the communities table.
type Community struct {
	ID          string
	Name        string
	Slug        string
	Description string
	CreatorID   string
	MemberCount int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// CommunityRepository defines the persistence operations for communities.
type CommunityRepository interface {
	// CreateCommunity inserts a new community record, sets creator as member+moderator,
	// and returns the populated Community with member_count=1.
	CreateCommunity(ctx context.Context, name, slug, description, creatorID string) (*Community, error)

	// GetCommunity retrieves a community by slug. Returns ErrCommunityNotFound if not found.
	GetCommunity(ctx context.Context, slug string) (*Community, error)

	// GetCommunityByID retrieves a community by UUID. Returns ErrCommunityNotFound if not found.
	GetCommunityByID(ctx context.Context, id string) (*Community, error)

	// JoinCommunity adds userID as a member of communityID. Returns ErrAlreadyMember on duplicate.
	JoinCommunity(ctx context.Context, communityID, userID string) error

	// LeaveCommunity removes userID from communityID. Returns ErrNotMember if not present.
	LeaveCommunity(ctx context.Context, communityID, userID string) error

	// IsMember returns true if userID is a member of communityID.
	IsMember(ctx context.Context, communityID, userID string) (bool, error)
}

// postgresCommunityRepository is the PostgreSQL implementation of CommunityRepository.
type postgresCommunityRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresCommunityRepository creates a new PostgreSQL-backed CommunityRepository.
func NewPostgresCommunityRepository(pool *pgxpool.Pool) CommunityRepository {
	return &postgresCommunityRepository{pool: pool}
}

// CreateCommunity inserts the community and atomically adds the creator as member + moderator,
// then sets member_count=1. All within a single transaction (COMM-05 auto-moderator).
func (r *postgresCommunityRepository) CreateCommunity(ctx context.Context, name, slug, description, creatorID string) (*Community, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	const insertCommunity = `
		INSERT INTO communities (name, slug, description, creator_id)
		VALUES ($1, $2, $3, $4)
		RETURNING id, name, slug, description, creator_id, member_count, created_at, updated_at`

	c := &Community{}
	err = tx.QueryRow(ctx, insertCommunity, name, slug, description, creatorID).Scan(
		&c.ID,
		&c.Name,
		&c.Slug,
		&c.Description,
		&c.CreatorID,
		&c.MemberCount,
		&c.CreatedAt,
		&c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	const insertMember = `INSERT INTO community_members (community_id, user_id) VALUES ($1, $2)`
	if _, err := tx.Exec(ctx, insertMember, c.ID, creatorID); err != nil {
		return nil, err
	}

	// COMM-05: creator is auto-assigned as moderator
	const insertModerator = `INSERT INTO community_moderators (community_id, user_id) VALUES ($1, $2)`
	if _, err := tx.Exec(ctx, insertModerator, c.ID, creatorID); err != nil {
		return nil, err
	}

	const updateCount = `UPDATE communities SET member_count = 1 WHERE id = $1`
	if _, err := tx.Exec(ctx, updateCount, c.ID); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	c.MemberCount = 1
	return c, nil
}

// GetCommunity retrieves a community by its slug.
// Parameterized query prevents SQL injection (T-03 threat model).
func (r *postgresCommunityRepository) GetCommunity(ctx context.Context, slug string) (*Community, error) {
	const query = `
		SELECT id, name, slug, description, creator_id, member_count, created_at, updated_at
		FROM communities
		WHERE slug = $1`

	c := &Community{}
	err := r.pool.QueryRow(ctx, query, slug).Scan(
		&c.ID,
		&c.Name,
		&c.Slug,
		&c.Description,
		&c.CreatorID,
		&c.MemberCount,
		&c.CreatedAt,
		&c.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCommunityNotFound
		}
		return nil, err
	}
	return c, nil
}

// GetCommunityByID retrieves a community by its UUID primary key.
// Parameterized query prevents SQL injection.
func (r *postgresCommunityRepository) GetCommunityByID(ctx context.Context, id string) (*Community, error) {
	const query = `
		SELECT id, name, slug, description, creator_id, member_count, created_at, updated_at
		FROM communities
		WHERE id = $1`

	c := &Community{}
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&c.ID,
		&c.Name,
		&c.Slug,
		&c.Description,
		&c.CreatorID,
		&c.MemberCount,
		&c.CreatedAt,
		&c.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCommunityNotFound
		}
		return nil, err
	}
	return c, nil
}

// JoinCommunity adds userID as a member of communityID and increments member_count atomically.
// Returns ErrAlreadyMember if the membership already exists.
func (r *postgresCommunityRepository) JoinCommunity(ctx context.Context, communityID, userID string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	const insertMember = `INSERT INTO community_members (community_id, user_id) VALUES ($1, $2)`
	_, err = tx.Exec(ctx, insertMember, communityID, userID)
	if err != nil {
		// Unique constraint violation: user is already a member
		if strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "unique") {
			return ErrAlreadyMember
		}
		return err
	}

	const updateCount = `UPDATE communities SET member_count = member_count + 1 WHERE id = $1`
	if _, err := tx.Exec(ctx, updateCount, communityID); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// LeaveCommunity removes userID from communityID and decrements member_count atomically.
// Returns ErrNotMember if the user is not a member.
func (r *postgresCommunityRepository) LeaveCommunity(ctx context.Context, communityID, userID string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	const deleteMember = `DELETE FROM community_members WHERE community_id = $1 AND user_id = $2`
	result, err := tx.Exec(ctx, deleteMember, communityID, userID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrNotMember
	}

	const updateCount = `UPDATE communities SET member_count = member_count - 1 WHERE id = $1`
	if _, err := tx.Exec(ctx, updateCount, communityID); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// IsMember returns true if userID is currently a member of communityID.
func (r *postgresCommunityRepository) IsMember(ctx context.Context, communityID, userID string) (bool, error) {
	const query = `
		SELECT EXISTS(
			SELECT 1 FROM community_members
			WHERE community_id = $1 AND user_id = $2
		)`

	var exists bool
	err := r.pool.QueryRow(ctx, query, communityID, userID).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}
