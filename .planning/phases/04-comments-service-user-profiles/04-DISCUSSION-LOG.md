# Phase 4: Comments Service + User Profiles - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-05-09
**Phase:** 4-Comments-Service-User-Profiles
**Areas discussed:** Service & DB boundary, Sort algorithm storage, Comment tree depth & UX

---

## Service & DB Boundary

| Option | Description | Selected |
|--------|-------------|----------|
| Own PostgreSQL container (port 5436) | Matches database-per-service pattern from posts/communities; full isolation | |
| Share posts DB (postgres-posts) | Comments live in postgres-posts on port 5433; simpler for portfolio | ✓ |
| Own container, Claude decides port | Own container but name/port TBD | |

**User's choice:** Share posts DB (postgres-posts)

---

| Option | Description | Selected |
|--------|-------------|----------|
| Separate service, shared DB | Own Go binary/container for comments, connects to posts DB | |
| Fold into posts service binary | Comments and profile endpoints added as RPCs to the existing posts service | ✓ |

**User's choice:** Fold into posts service binary

---

| Option | Description | Selected |
|--------|-------------|----------|
| Compute on read from comment_votes | SUM of upvotes - downvotes from comment_votes at query time | ✓ |
| Cached counter on users table | Store comment_karma on users table, increment/decrement on each vote | |
| Compute on read, Claude optimizes | Compute on read; Claude may add materialized view or Redis cache | |

**User's choice:** Compute on read from comment_votes

---

| Option | Description | Selected |
|--------|-------------|----------|
| Posts service handles all karma queries | Single profile handler aggregates post + comment karma from posts DB | ✓ |
| Two separate API calls, frontend aggregates | Frontend makes two calls; posts service provides each separately | |

**User's choice:** Posts service handles all karma queries

---

## Sort Algorithm Storage

| Option | Description | Selected |
|--------|-------------|----------|
| Pre-computed column (like hot_score in posts) | `best_score REAL` column on comments table + index; recomputed on vote | ✓ |
| Computed on read (formula in ORDER BY) | Wilson score formula inside ORDER BY clause; no extra column | |

**User's choice:** Pre-computed column (like hot_score in posts)

---

| Option | Description | Selected |
|--------|-------------|----------|
| Pre-computed controversial_score column | Add controversial_score REAL column to comments | |
| Computed on read in ORDER BY | Formula `(upvotes+downvotes)/(ABS(upvotes-downvotes)+1)` in ORDER BY | |
| Claude decides | Claude chooses best approach | ✓ |

**User's choice:** Claude decides

---

| Option | Description | Selected |
|--------|-------------|----------|
| Synchronous update in vote handler | Scores recomputed in same transaction as vote upsert | ✓ |
| Async via Kafka event | Eventually consistent via Kafka-triggered recalculation | |

**User's choice:** Synchronous update in vote handler

---

## Comment Tree Depth & UX

| Option | Description | Selected |
|--------|-------------|----------|
| Full tree always (all depths in one query) | CTE fetches all comments up to depth 8 in one query | ✓ |
| Lazy load beyond depth 3 | Initial load depth 1-3; deeper replies fetched on demand | |
| Claude decides threshold | CTE fetches 1-5, collapse beyond; Claude decides | |

**User's choice:** Full tree always (all depths in one query)

---

| Option | Description | Selected |
|--------|-------------|----------|
| Flat list with parent_id (frontend builds tree) | API returns flat list; frontend (Phase 9) builds tree client-side | ✓ |
| Nested JSON tree (backend nests the response) | API returns recursive nested JSON; more complex backend builder | |

**User's choice:** Flat list with parent_id (frontend builds tree)

---

| Option | Description | Selected |
|--------|-------------|----------|
| Sort applies to top-level only; replies always New | Sort param controls top-level ordering; replies are always created_at ASC | ✓ |
| Sort applies recursively to all depths | Sort param applied at every level of the tree | |

**User's choice:** Sort applies to top-level only; replies always New

---

## Claude's Discretion

- **Controversial sort storage**: Claude chooses between pre-computed column vs. inline formula in ORDER BY
- **Proto package for comments**: `posts.v1` extension vs. new `comments.v1` package — Claude decides based on message coupling
- **Pagination strategy**: Cursor-based vs. offset for user profile tabs (cursor recommended)
- **Partial indexes**: Whether to add `WHERE NOT is_deleted` partial indexes on comment sort columns
- **Column naming**: Beyond `best_score`, exact names for other sort columns

## Deferred Ideas

- Separate `comments` PostgreSQL container (own DB per service) → possible Phase 8 refactor
- Lazy-loading of deep comment sub-threads → Phase 9 frontend
- Real-time comment count updates → Phase 9 or v2
- Comment collapse/expand UI → Phase 9 frontend
- Notification on comment reply → Phase 6
- Search indexing of comments → Phase 5
