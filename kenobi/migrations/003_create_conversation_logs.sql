CREATE TABLE conversation_logs (
  id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  session_id    UUID NOT NULL,
  turn_index    INTEGER NOT NULL,
  model         TEXT NOT NULL,
  user_message  TEXT NOT NULL,
  context       JSONB NOT NULL DEFAULT '[]',
  tool_calls    JSONB NOT NULL DEFAULT '[]',
  response      TEXT NOT NULL,
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX conversation_logs_session_idx ON conversation_logs (session_id, turn_index);
CREATE INDEX conversation_logs_created_idx ON conversation_logs (created_at DESC);
