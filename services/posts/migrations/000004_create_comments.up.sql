CREATE TABLE IF NOT EXISTS comments (
    id                  UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    post_id             UUID        NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    parent_comment_id   UUID        REFERENCES comments(id) ON DELETE CASCADE,
    author_id           UUID        NOT NULL,
    body                TEXT        NOT NULL CHECK (char_length(body) <= 10000),
    upvotes             INT         NOT NULL DEFAULT 0,
    downvotes           INT         NOT NULL DEFAULT 0,
    score               INT         NOT NULL DEFAULT 0,
    best_score          REAL        NOT NULL DEFAULT 0.0,
    controversial_score REAL        NOT NULL DEFAULT 0.0,
    depth               INT         NOT NULL DEFAULT 0,
    is_deleted          BOOLEAN     NOT NULL DEFAULT false,
    is_removed          BOOLEAN     NOT NULL DEFAULT false,
    edited_at           TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_comments_post_best   ON comments (post_id, best_score DESC, id DESC) WHERE NOT is_deleted AND parent_comment_id IS NULL;
CREATE INDEX idx_comments_post_new    ON comments (post_id, created_at DESC, id DESC) WHERE NOT is_deleted AND parent_comment_id IS NULL;
CREATE INDEX idx_comments_post_top    ON comments (post_id, score DESC, id DESC) WHERE NOT is_deleted AND parent_comment_id IS NULL;
CREATE INDEX idx_comments_post_contro ON comments (post_id, controversial_score DESC, id DESC) WHERE NOT is_deleted AND parent_comment_id IS NULL;
CREATE INDEX idx_comments_parent      ON comments (parent_comment_id, created_at ASC);
CREATE INDEX idx_comments_author      ON comments (author_id, created_at DESC);
