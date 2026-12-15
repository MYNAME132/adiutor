package logs

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository is the append-only data-access layer for conversation logs.
type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) InsertLog(ctx context.Context, entry LogEntry) (InsertResult, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return InsertResult{}, err
	}
	defer tx.Rollback(ctx)

	var res InsertResult
	var createdAt time.Time
	row := tx.QueryRow(ctx,
		`INSERT INTO conversation_logs
		   (session_id, turn_index, model, user_message, context, response)
		 VALUES ($1, $2, $3, $4, $5::jsonb, $6)
		 RETURNING id, created_at`,
		entry.SessionID, entry.TurnIndex, entry.Model, entry.UserMessage,
		jsonOrEmpty(entry.Context), entry.Response)
	if err := row.Scan(&res.ID, &createdAt); err != nil {
		return InsertResult{}, err
	}
	res.CreatedAt = createdAt.Format(time.RFC3339Nano)

	for _, tc := range entry.ToolCalls {
		argsJSON, err := json.Marshal(tc.Arguments)
		if err != nil {
			return InsertResult{}, err
		}
		if _, err = tx.Exec(ctx,
			`INSERT INTO tool_calls (log_id, name, arguments, result) VALUES ($1, $2, $3::jsonb, $4)`,
			res.ID, tc.Name, string(argsJSON), tc.Result,
		); err != nil {
			return InsertResult{}, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return InsertResult{}, err
	}
	return res, nil
}

// jsonOrEmpty defaults absent or JSON-null JSONB values to "[]".
func jsonOrEmpty(raw []byte) string {
	s := strings.TrimSpace(string(raw))
	if s == "" || s == "null" {
		return "[]"
	}
	return s
}
