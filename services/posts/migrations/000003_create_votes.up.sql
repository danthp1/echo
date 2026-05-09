CREATE TYPE vote_direction AS ENUM ('up', 'down');

CREATE TABLE IF NOT EXISTS votes (
    user_id    UUID           NOT NULL,
    post_id    UUID           NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    direction  vote_direction NOT NULL,
    created_at TIMESTAMPTZ    NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ    NOT NULL DEFAULT now(),
    PRIMARY KEY  (user_id, post_id)
);

CREATE INDEX idx_votes_post ON votes (post_id);
