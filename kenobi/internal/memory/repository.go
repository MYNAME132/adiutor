package memory

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository is the pure data-access layer for memories. It knows nothing about
// embeddings — the embedding literal is supplied by the service layer.
type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) FindAll(ctx context.Context) ([]MemoryEntry, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT m.id, m.type, m.content, m.tags, m.session_id, sg.name, m.created_at
		 FROM memories m
		 LEFT JOIN skill_groups sg ON m.skill_group_id = sg.id
		 ORDER BY m.created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	entries := make([]MemoryEntry, 0)
	for rows.Next() {
		entry, scanErr := scanEntry(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return entries, nil
}

func (r *Repository) Insert(ctx context.Context, memType MemoryType, content string, tags []string, sessionID string, skillGroup string, embedding string) (MemoryEntry, error) {
	var sid *string
	if sessionID != "" {
		sid = &sessionID
	}
	row := r.pool.QueryRow(ctx,
		`WITH ins AS (
		   INSERT INTO memories (type, content, tags, session_id, skill_group_id, embedding)
		   VALUES ($1, $2, $3, $4,
		     (SELECT id FROM skill_groups WHERE name = NULLIF($5,'')),
		     $6::vector)
		   RETURNING id, type, content, tags, session_id, skill_group_id, created_at
		 )
		 SELECT ins.id, ins.type, ins.content, ins.tags, ins.session_id, sg.name, ins.created_at
		 FROM ins
		 LEFT JOIN skill_groups sg ON ins.skill_group_id = sg.id`,
		memType, content, tags, sid, skillGroup, embedding)
	return scanEntry(row)
}

func (r *Repository) FindBySkillGroups(ctx context.Context, groups []string) ([]MemoryEntry, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT m.id, m.type, m.content, m.tags, m.session_id, sg.name, m.created_at
		 FROM memories m
		 INNER JOIN skill_groups sg ON m.skill_group_id = sg.id
		 WHERE sg.name = ANY($1::text[])
		 ORDER BY sg.name, m.created_at DESC`,
		groups)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	entries := make([]MemoryEntry, 0)
	for rows.Next() {
		entry, scanErr := scanEntry(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return entries, nil
}

func (r *Repository) Remove(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM memories WHERE id = $1`, id)
	return err
}

// scannable is satisfied by both pgx.Row and pgx.Rows.
type scannable interface {
	Scan(dest ...any) error
}

func scanEntry(row scannable) (MemoryEntry, error) {
	var entry MemoryEntry
	var createdAt time.Time
	if err := row.Scan(&entry.ID, &entry.Type, &entry.Content, &entry.Tags, &entry.SessionID, &entry.SkillGroup, &createdAt); err != nil {
		return MemoryEntry{}, err
	}
	if entry.Tags == nil {
		entry.Tags = []string{}
	}
	entry.CreatedAt = createdAt.Format(time.RFC3339Nano)
	return entry, nil
}
