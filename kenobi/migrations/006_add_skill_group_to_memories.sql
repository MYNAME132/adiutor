ALTER TABLE memories ADD COLUMN skill_group TEXT;
CREATE INDEX memories_skill_group_idx ON memories (skill_group);
