package search

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository runs the pgvector cosine-similarity query. The query vector is
// supplied as a text literal by the service layer.
type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) SemanticSearch(ctx context.Context, vecLiteral string, topK int, threshold float64) ([]SearchResult, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT m.id, m.type, m.content, m.tags, m.session_id, sg.name, m.created_at,
		        1 - (m.embedding <=> $1::vector) AS score
		 FROM memories m
		 LEFT JOIN skill_groups sg ON m.skill_group_id = sg.id
		 WHERE m.embedding IS NOT NULL
		   AND m.skill_group_id IS NULL
		   AND 1 - (m.embedding <=> $1::vector) >= $2
		 ORDER BY score DESC
		 LIMIT $3`,
		vecLiteral, threshold, topK)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results := make([]SearchResult, 0)
	for rows.Next() {
		var sr SearchResult
		var createdAt time.Time
		if scanErr := rows.Scan(&sr.ID, &sr.Type, &sr.Content, &sr.Tags, &sr.SessionID, &sr.SkillGroup, &createdAt, &sr.Score); scanErr != nil {
			return nil, scanErr
		}
		if sr.Tags == nil {
			sr.Tags = []string{}
		}
		sr.CreatedAt = createdAt.Format(time.RFC3339Nano)
		results = append(results, sr)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return results, nil
}
