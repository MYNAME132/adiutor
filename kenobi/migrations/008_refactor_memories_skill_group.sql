ALTER TABLE memories DROP COLUMN skill_group;
ALTER TABLE memories ADD COLUMN skill_group_id UUID REFERENCES skill_groups(id) ON DELETE SET NULL;
CREATE INDEX memories_skill_group_id_idx ON memories (skill_group_id);
