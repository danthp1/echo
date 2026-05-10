CREATE TABLE IF NOT EXISTS community_bans (
    community_id UUID NOT NULL REFERENCES communities(id) ON DELETE CASCADE,
    user_id      UUID NOT NULL,
    banned_by    UUID NOT NULL,
    reason       TEXT,
    banned_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY  (community_id, user_id)
);

CREATE INDEX idx_community_bans_user ON community_bans (user_id);
