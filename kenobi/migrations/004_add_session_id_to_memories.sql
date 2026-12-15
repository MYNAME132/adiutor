ALTER TABLE memories ADD COLUMN session_id UUID;
CREATE INDEX IF NOT EXISTS memories_session_id_idx ON memories (session_id);
