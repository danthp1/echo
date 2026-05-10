package repository

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrPostNotFound is returned when no post matches the query.
var ErrPostNotFound = errors.New("post not found")

// Post represents a post record from the posts table.
type Post struct {
	ID          string
	CommunityID string
	AuthorID    string
	Title       string
	Body        *string    // nil for non-text posts
	URL         *string    // nil for non-link posts
	PostType    string     // "text", "link", "image"
	Upvotes     int
	Downvotes   int
	Score       int
	HotScore    float64
	IsDeleted   bool
	IsRemoved   bool
	RemovedBy   *string
	IsStickied  bool
	ImageURL    *string
	OGTitle     *string
	OGImage     *string
	EditedAt    *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// PostRepository defines the persistence operations for posts.
type PostRepository interface {
	// CreatePost inserts a new post and returns the populated Post record.
	CreatePost(ctx context.Context, communityID, authorID, title string, body, url *string, postType string) (*Post, error)

	// GetPost retrieves a post by its UUID. Returns ErrPostNotFound if not found.
	GetPost(ctx context.Context, postID string) (*Post, error)

	// UpdatePost updates the title and body of a post, setting edited_at.
	// Returns ErrPostNotFound if the post is deleted or not found.
	UpdatePost(ctx context.Context, postID, title string, body *string) (*Post, error)

	// DeletePost soft-deletes a post by setting is_deleted=true.
	DeletePost(ctx context.Context, postID string) error

	// GetPostCreatedAt returns the created_at timestamp for a post.
	// Used by the vote service to compute hot_score.
	GetPostCreatedAt(ctx context.Context, postID string) (time.Time, error)

	// ListPosts returns posts for a community using keyset pagination.
	// sort: "hot", "new", "top"
	// timeFilter: "all", "day", "week", "month", "year" (only used for sort="top")
	// cursorValue: sort-column value from last item in previous page (empty = first page)
	// cursorID: UUID tiebreaker from last item in previous page (empty = first page)
	// limit: maximum number of posts to return
	ListPosts(ctx context.Context, communityID string, sort string, timeFilter string, cursorValue string, cursorID string, limit int) ([]*Post, error)

	// ListUserPosts returns posts by a specific user using keyset pagination (created_at DESC).
	// cursorValue: created_at as UnixNano string from last item (empty = first page)
	// cursorID: UUID tiebreaker from last item (empty = first page)
	// limit: maximum number of posts to return
	ListUserPosts(ctx context.Context, userID, cursorValue, cursorID string, limit int) ([]*Post, error)

	// GetPostKarma returns the sum of score for all non-deleted posts by a user.
	// Returns 0 if the user has no qualifying posts (COALESCE handles NULL from empty result).
	GetPostKarma(ctx context.Context, userID string) (int, error)

	// RemovePost marks a post as removed by a moderator (is_removed=true, removed_by=moderator UUID).
	// This is distinct from soft-deletion — removed posts are hidden from feeds but the record persists.
	RemovePost(ctx context.Context, postID, removedBy string) error

	// StickyPost sets or clears the sticky flag for a post in a community.
	// If sticky=true, any previously-stickied post in the community is cleared first (at most one sticky per community).
	// Returns the updated post after the operation.
	StickyPost(ctx context.Context, communityID, postID string, sticky bool) (*Post, error)

	// UpdateOGP persists Open Graph Protocol metadata (title and image) for a link post.
	// Called by the OGP Kafka consumer after scraping the post URL.
	UpdateOGP(ctx context.Context, postID, ogTitle, ogImage string) error

	// UpdateImageURL persists the MinIO image URL for an image-type post.
	// Called after a successful upload to MinIO.
	UpdateImageURL(ctx context.Context, postID, imageURL string) error

	// GetStickyPost returns the currently-stickied post for a community, or nil if none.
	GetStickyPost(ctx context.Context, communityID string) (*Post, error)
}

// postgresPostRepository is the PostgreSQL implementation of PostRepository.
type postgresPostRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresPostRepository creates a new PostgreSQL-backed PostRepository.
func NewPostgresPostRepository(pool *pgxpool.Pool) PostRepository {
	return &postgresPostRepository{pool: pool}
}

// scanPost scans a row into a Post struct — used by CreatePost, GetPost, UpdatePost.
func scanPost(row pgx.Row) (*Post, error) {
	p := &Post{}
	err := row.Scan(
		&p.ID,
		&p.CommunityID,
		&p.AuthorID,
		&p.Title,
		&p.Body,
		&p.URL,
		&p.PostType,
		&p.Upvotes,
		&p.Downvotes,
		&p.Score,
		&p.HotScore,
		&p.IsDeleted,
		&p.IsRemoved,
		&p.RemovedBy,
		&p.IsStickied,
		&p.ImageURL,
		&p.OGTitle,
		&p.OGImage,
		&p.EditedAt,
		&p.CreatedAt,
		&p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return p, nil
}

const postColumns = `id, community_id, author_id, title, body, url, post_type,
	upvotes, downvotes, score, hot_score, is_deleted, is_removed, removed_by, is_stickied,
	image_url, og_title, og_image, edited_at, created_at, updated_at`

// CreatePost inserts a new post row and returns all columns via RETURNING.
// Parameterized query prevents SQL injection (T-03 threat model).
func (r *postgresPostRepository) CreatePost(ctx context.Context, communityID, authorID, title string, body, url *string, postType string) (*Post, error) {
	const query = `
		INSERT INTO posts (community_id, author_id, title, body, url, post_type)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING ` + postColumns

	p, err := scanPost(r.pool.QueryRow(ctx, query, communityID, authorID, title, body, url, postType))
	if err != nil {
		return nil, err
	}
	return p, nil
}

// GetPost retrieves the post with the given UUID primary key.
// Returns ErrPostNotFound if no matching post exists.
// Parameterized query prevents SQL injection.
func (r *postgresPostRepository) GetPost(ctx context.Context, postID string) (*Post, error) {
	const query = `
		SELECT ` + postColumns + `
		FROM posts
		WHERE id = $1`

	p, err := scanPost(r.pool.QueryRow(ctx, query, postID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPostNotFound
		}
		return nil, err
	}
	return p, nil
}

// UpdatePost updates title and body for a non-deleted post and sets edited_at=now().
// Returns ErrPostNotFound if the post is deleted or does not exist.
// T-03-04: authorization (author check) happens in service layer before calling this.
func (r *postgresPostRepository) UpdatePost(ctx context.Context, postID, title string, body *string) (*Post, error) {
	const query = `
		UPDATE posts
		SET title = $2, body = $3, edited_at = now(), updated_at = now()
		WHERE id = $1 AND NOT is_deleted
		RETURNING ` + postColumns

	p, err := scanPost(r.pool.QueryRow(ctx, query, postID, title, body))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPostNotFound
		}
		return nil, err
	}
	return p, nil
}

// DeletePost soft-deletes a post by setting is_deleted=true.
// Does not return an error if the post is already deleted.
// T-03-04: authorization (author check) happens in service layer before calling this.
func (r *postgresPostRepository) DeletePost(ctx context.Context, postID string) error {
	const query = `UPDATE posts SET is_deleted = true, updated_at = now() WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, postID)
	return err
}

// GetPostCreatedAt returns the created_at timestamp for a post.
// Used by the vote service to compute Hacker News-style hot_score.
func (r *postgresPostRepository) GetPostCreatedAt(ctx context.Context, postID string) (time.Time, error) {
	const query = `SELECT created_at FROM posts WHERE id = $1`
	var createdAt time.Time
	err := r.pool.QueryRow(ctx, query, postID).Scan(&createdAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return time.Time{}, ErrPostNotFound
		}
		return time.Time{}, err
	}
	return createdAt, nil
}

// ListPosts returns a page of posts for a community, sorted by hot_score, created_at, or score.
// Uses keyset (cursor) pagination for stable, index-friendly paging without OFFSET.
// T-03-08: limit is clamped to max 50 by the service layer before calling this method.
func (r *postgresPostRepository) ListPosts(ctx context.Context, communityID string, sort string, timeFilter string, cursorValue string, cursorID string, limit int) ([]*Post, error) {
	// Compute time threshold in Go — passed as a typed parameter to avoid SQL injection (CR-04).
	timeThreshold := timeFilterToThreshold(timeFilter)

	var (
		query string
		args  []any
	)

	switch sort {
	case "new":
		if cursorValue == "" {
			// First page: no cursor condition
			query = `
				SELECT ` + postColumns + `
				FROM posts
				WHERE community_id = $1 AND NOT is_deleted
				ORDER BY created_at DESC, id DESC
				LIMIT $2`
			args = []any{communityID, limit}
		} else {
			query = `
				SELECT ` + postColumns + `
				FROM posts
				WHERE community_id = $1 AND NOT is_deleted
				  AND (created_at < $2::timestamptz OR (created_at = $2::timestamptz AND id::text < $3))
				ORDER BY created_at DESC, id DESC
				LIMIT $4`
			args = []any{communityID, cursorValue, cursorID, limit}
		}

	case "top":
		if cursorValue == "" {
			// First page: no cursor condition
			// CR-04: time threshold is a typed timestamptz parameter, not interpolated SQL.
			query = `
				SELECT ` + postColumns + `
				FROM posts
				WHERE community_id = $1 AND NOT is_deleted
				  AND ($2::timestamptz IS NULL OR created_at > $2::timestamptz)
				ORDER BY score DESC, id DESC
				LIMIT $3`
			args = []any{communityID, timeThreshold, limit}
		} else {
			// CR-04: time threshold is a typed timestamptz parameter, not interpolated SQL.
			query = `
				SELECT ` + postColumns + `
				FROM posts
				WHERE community_id = $1 AND NOT is_deleted
				  AND ($2::timestamptz IS NULL OR created_at > $2::timestamptz)
				  AND (score < $3::int OR (score = $3::int AND id::text < $4))
				ORDER BY score DESC, id DESC
				LIMIT $5`
			args = []any{communityID, timeThreshold, cursorValue, cursorID, limit}
		}

	default: // "hot"
		if cursorValue == "" {
			// First page: no cursor condition
			query = `
				SELECT ` + postColumns + `
				FROM posts
				WHERE community_id = $1 AND NOT is_deleted
				ORDER BY hot_score DESC, id DESC
				LIMIT $2`
			args = []any{communityID, limit}
		} else {
			query = `
				SELECT ` + postColumns + `
				FROM posts
				WHERE community_id = $1 AND NOT is_deleted
				  AND (hot_score < $2::real OR (hot_score = $2::real AND id::text < $3))
				ORDER BY hot_score DESC, id DESC
				LIMIT $4`
			args = []any{communityID, cursorValue, cursorID, limit}
		}
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []*Post
	for rows.Next() {
		p := &Post{}
		if err := rows.Scan(
			&p.ID,
			&p.CommunityID,
			&p.AuthorID,
			&p.Title,
			&p.Body,
			&p.URL,
			&p.PostType,
			&p.Upvotes,
			&p.Downvotes,
			&p.Score,
			&p.HotScore,
			&p.IsDeleted,
			&p.IsRemoved,
			&p.RemovedBy,
			&p.IsStickied,
			&p.ImageURL,
			&p.OGTitle,
			&p.OGImage,
			&p.EditedAt,
			&p.CreatedAt,
			&p.UpdatedAt,
		); err != nil {
			return nil, err
		}
		posts = append(posts, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return posts, nil
}

// timeFilterToThreshold converts a time filter string to a *time.Time threshold.
// Returns nil for "all" (no time constraint). The threshold is passed as a typed
// timestamptz parameter to prevent SQL injection (CR-04 fix).
func timeFilterToThreshold(filter string) *time.Time {
	var d time.Duration
	switch filter {
	case "day":
		d = 24 * time.Hour
	case "week":
		d = 7 * 24 * time.Hour
	case "month":
		d = 30 * 24 * time.Hour
	case "year":
		d = 365 * 24 * time.Hour
	default:
		return nil // "all" — no time constraint
	}
	t := time.Now().Add(-d)
	return &t
}

// ListUserPosts returns a page of non-deleted posts by a user, ordered by
// created_at DESC, id DESC. Uses keyset pagination for stable paging.
// T-04-10: limit is clamped by the service layer before calling this method.
func (r *postgresPostRepository) ListUserPosts(ctx context.Context, userID, cursorValue, cursorID string, limit int) ([]*Post, error) {
	var (
		query string
		args  []any
	)

	if cursorValue == "" {
		query = `
			SELECT ` + postColumns + `
			FROM posts
			WHERE author_id = $1 AND NOT is_deleted
			ORDER BY created_at DESC, id DESC
			LIMIT $2`
		args = []any{userID, limit}
	} else {
		// cursorValue is UnixNano timestamp from EncodeNewCursor
		ts, _ := strconv.ParseInt(cursorValue, 10, 64)
		cursorTime := time.Unix(0, ts)
		query = `
			SELECT ` + postColumns + `
			FROM posts
			WHERE author_id = $1 AND NOT is_deleted
			  AND (created_at < $2::timestamptz OR (created_at = $2::timestamptz AND id::text < $3))
			ORDER BY created_at DESC, id DESC
			LIMIT $4`
		args = []any{userID, cursorTime, cursorID, limit}
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list user posts: %w", err)
	}
	defer rows.Close()

	var posts []*Post
	for rows.Next() {
		p := &Post{}
		if err := rows.Scan(
			&p.ID,
			&p.CommunityID,
			&p.AuthorID,
			&p.Title,
			&p.Body,
			&p.URL,
			&p.PostType,
			&p.Upvotes,
			&p.Downvotes,
			&p.Score,
			&p.HotScore,
			&p.IsDeleted,
			&p.IsRemoved,
			&p.RemovedBy,
			&p.IsStickied,
			&p.ImageURL,
			&p.OGTitle,
			&p.OGImage,
			&p.EditedAt,
			&p.CreatedAt,
			&p.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("list user posts scan: %w", err)
		}
		posts = append(posts, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list user posts rows: %w", err)
	}
	return posts, nil
}

// GetPostKarma returns the sum of score for all non-deleted posts by a user.
// Returns 0 if the user has no qualifying posts (COALESCE handles NULL from empty result).
func (r *postgresPostRepository) GetPostKarma(ctx context.Context, userID string) (int, error) {
	var karma int
	err := r.pool.QueryRow(ctx, `SELECT COALESCE(SUM(score), 0) FROM posts WHERE author_id = $1 AND NOT is_deleted`, userID).Scan(&karma)
	if err != nil {
		return 0, fmt.Errorf("get post karma: %w", err)
	}
	return karma, nil
}

// RemovePost marks a post as removed by a moderator.
// Sets is_removed=true and removed_by=moderator UUID.
// This is distinct from soft-deletion — the record persists but is hidden from feeds.
// Parameterized query prevents SQL injection.
// WR-02: AND NOT is_removed prevents silently overwriting removed_by on an already-removed post.
func (r *postgresPostRepository) RemovePost(ctx context.Context, postID, removedBy string) error {
	const query = `
		UPDATE posts
		SET is_removed = true, removed_by = $2::uuid, updated_at = now()
		WHERE id = $1 AND NOT is_deleted AND NOT is_removed`
	result, err := r.pool.Exec(ctx, query, postID, removedBy)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrPostNotFound
	}
	return nil
}

// StickyPost sets or clears the sticky flag for a post in a community.
// When sticky=true, any previously stickied post in the community is cleared first,
// ensuring at most one sticky post per community at a time.
// Returns the updated post.
func (r *postgresPostRepository) StickyPost(ctx context.Context, communityID, postID string, sticky bool) (*Post, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	// Clear any existing sticky post in this community (except the target post itself).
	const clearSticky = `
		UPDATE posts
		SET is_stickied = false, updated_at = now()
		WHERE community_id = $1 AND is_stickied = true AND id != $2`
	if _, err := tx.Exec(ctx, clearSticky, communityID, postID); err != nil {
		return nil, err
	}

	// Set (or clear) the sticky flag on the target post.
	const setSticky = `
		UPDATE posts
		SET is_stickied = $3, updated_at = now()
		WHERE id = $2
		RETURNING ` + postColumns
	p, err := scanPost(tx.QueryRow(ctx, setSticky, communityID, postID, sticky))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPostNotFound
		}
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return p, nil
}

// UpdateOGP persists Open Graph Protocol metadata for a link post.
// Called by the OGP Kafka consumer after scraping the post URL.
func (r *postgresPostRepository) UpdateOGP(ctx context.Context, postID, ogTitle, ogImage string) error {
	const query = `
		UPDATE posts
		SET og_title = $2, og_image = $3, updated_at = now()
		WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, postID, ogTitle, ogImage)
	return err
}

// UpdateImageURL persists the MinIO image URL for an image-type post.
// Called after a successful upload to MinIO.
func (r *postgresPostRepository) UpdateImageURL(ctx context.Context, postID, imageURL string) error {
	const query = `
		UPDATE posts
		SET image_url = $2, updated_at = now()
		WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, postID, imageURL)
	return err
}

// GetStickyPost returns the currently-stickied, non-deleted, non-removed post
// for a community. Returns nil with ErrPostNotFound if no sticky post exists.
func (r *postgresPostRepository) GetStickyPost(ctx context.Context, communityID string) (*Post, error) {
	const query = `
		SELECT ` + postColumns + `
		FROM posts
		WHERE community_id = $1
		  AND is_stickied = true
		  AND NOT is_deleted
		  AND NOT is_removed
		LIMIT 1`

	p, err := scanPost(r.pool.QueryRow(ctx, query, communityID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPostNotFound
		}
		return nil, err
	}
	return p, nil
}
