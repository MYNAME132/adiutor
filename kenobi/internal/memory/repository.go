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
		`SELECT id, type, content, tags, created_at FROM memories ORDER BY created_at DESC`)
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

func (r *Repository) Insert(ctx context.Context, memType MemoryType, content string, tags []string, embedding string) (MemoryEntry, error) {
	row := r.pool.QueryRow(ctx,
		`INSERT INTO memories (type, content, tags, embedding)
		 VALUES ($1, $2, $3, $4::vector)
		 RETURNING id, type, content, tags, created_at`,
		memType, content, tags, embedding)
	return scanEntry(row)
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
	if err := row.Scan(&entry.ID, &entry.Type, &entry.Content, &entry.Tags, &createdAt); err != nil {
		return MemoryEntry{}, err
	}
	if entry.Tags == nil {
		entry.Tags = []string{}
	}
	entry.CreatedAt = createdAt.Format(time.RFC3339Nano)
	return entry, nil
}
