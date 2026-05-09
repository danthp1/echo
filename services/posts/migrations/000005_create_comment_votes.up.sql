CREATE TABLE IF NOT EXISTS comment_votes (
    user_id     UUID           NOT NULL,
    comment_id  UUID           NOT NULL REFERENCES comments(id) ON DELETE CASCADE,
    direction   vote_direction NOT NULL,
    created_at  TIMESTAMPTZ    NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ    NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, comment_id)
);

CREATE INDEX idx_comment_votes_comment ON comment_votes (comment_id);
