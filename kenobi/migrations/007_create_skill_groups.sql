CREATE TABLE skill_groups (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name        TEXT NOT NULL UNIQUE,
  description TEXT NOT NULL DEFAULT '',
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO skill_groups (name, description) VALUES
  ('read',     'Rules for reading files and understanding content'),
  ('search',   'Rules for finding files, symbols, and code patterns'),
  ('navigate', 'Rules for understanding and tracing code architecture'),
  ('track',    'Rules for understanding git history and changes'),
  ('write',    'Rules for editing and creating files');
