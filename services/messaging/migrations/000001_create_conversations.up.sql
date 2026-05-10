CREATE TYPE notif_type AS ENUM ('post_reply', 'comment_reply', 'dm');

CREATE TABLE IF NOT EXISTS conversations (
    id               UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    participant_a_id UUID        NOT NULL,
    participant_b_id UUID        NOT NULL,
    last_message_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT uq_participants UNIQUE (participant_a_id, participant_b_id),
    CONSTRAINT chk_ordering CHECK (participant_a_id < participant_b_id)
);

CREATE INDEX idx_conversations_participant_a ON conversations (participant_a_id, last_message_at DESC);
CREATE INDEX idx_conversations_participant_b ON conversations (participant_b_id, last_message_at DESC);
