CREATE TYPE post_type AS ENUM ('text', 'link', 'image');

CREATE TABLE IF NOT EXISTS posts (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    community_id UUID        NOT NULL REFERENCES communities(id) ON DELETE CASCADE,
    author_id    UUID        NOT NULL,
    title        TEXT        NOT NULL CHECK (char_length(title) <= 300),
    body         TEXT,
    url          TEXT,
    image_key    TEXT,
    post_type    post_type   NOT NULL,
    upvotes      INT         NOT NULL DEFAULT 0,
    downvotes    INT         NOT NULL DEFAULT 0,
    score        INT         NOT NULL DEFAULT 0,
    hot_score    REAL        NOT NULL DEFAULT 0.0,
    is_deleted   BOOLEAN     NOT NULL DEFAULT false,
    is_removed   BOOLEAN     NOT NULL DEFAULT false,
    edited_at    TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_posts_community_hot  ON posts (community_id, hot_score DESC, id DESC)  WHERE NOT is_deleted;
CREATE INDEX idx_posts_community_new  ON posts (community_id, created_at DESC, id DESC) WHERE NOT is_deleted;
CREATE INDEX idx_posts_community_top  ON posts (community_id, score DESC, id DESC)       WHERE NOT is_deleted;
CREATE INDEX idx_posts_community_time ON posts (community_id, created_at DESC)           WHERE NOT is_deleted;
CREATE INDEX idx_posts_author         ON posts (author_id);
