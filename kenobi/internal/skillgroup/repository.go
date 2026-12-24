package skillgroup

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) FindAll(ctx context.Context) ([]SkillGroup, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, name, description, created_at FROM skill_groups ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	groups := make([]SkillGroup, 0)
	for rows.Next() {
		g, scanErr := scanGroup(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		groups = append(groups, g)
	}
	return groups, rows.Err()
}

func (r *Repository) Insert(ctx context.Context, name, description string) (SkillGroup, error) {
	row := r.pool.QueryRow(ctx,
		`INSERT INTO skill_groups (name, description)
		 VALUES ($1, $2)
		 RETURNING id, name, description, created_at`,
		name, description)
	return scanGroup(row)
}

func (r *Repository) Remove(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM skill_groups WHERE id = $1`, id)
	return err
}

type scannable interface {
	Scan(dest ...any) error
}

func scanGroup(row scannable) (SkillGroup, error) {
	var g SkillGroup
	var createdAt time.Time
	if err := row.Scan(&g.ID, &g.Name, &g.Description, &createdAt); err != nil {
		return SkillGroup{}, err
	}
	g.CreatedAt = createdAt.Format(time.RFC3339Nano)
	return g, nil
}
