CREATE TABLE IF NOT EXISTS memories (
  id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  type       TEXT NOT NULL,
  content    TEXT NOT NULL,
  tags       TEXT[] NOT NULL DEFAULT '{}',
  embedding  vector(768),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS memories_hnsw
  ON memories USING hnsw (embedding vector_cosine_ops);
