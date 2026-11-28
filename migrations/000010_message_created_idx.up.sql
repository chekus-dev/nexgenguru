CREATE INDEX IF NOT EXISTS messages_created_idx
    ON messages (created_at DESC);
