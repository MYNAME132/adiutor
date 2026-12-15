CREATE TABLE tool_calls (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  log_id      UUID NOT NULL REFERENCES conversation_logs(id) ON DELETE CASCADE,
  name        TEXT NOT NULL,
  arguments   JSONB NOT NULL DEFAULT '{}',
  result      TEXT NOT NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX tool_calls_log_id_idx ON tool_calls (log_id);

ALTER TABLE conversation_logs DROP COLUMN tool_calls;
