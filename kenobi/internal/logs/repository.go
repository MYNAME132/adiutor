package logs

import (
	"context"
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
	contextJSON := jsonOrEmpty(entry.Context)
	toolCallsJSON := jsonOrEmpty(entry.ToolCalls)

	var res InsertResult
	var createdAt time.Time
	row := r.pool.QueryRow(ctx,
		`INSERT INTO conversation_logs
		   (session_id, turn_index, model, user_message, context, tool_calls, response)
		 VALUES ($1, $2, $3, $4, $5::jsonb, $6::jsonb, $7)
		 RETURNING id, created_at`,
		entry.SessionID, entry.TurnIndex, entry.Model, entry.UserMessage,
		contextJSON, toolCallsJSON, entry.Response)
	if err := row.Scan(&res.ID, &createdAt); err != nil {
		return InsertResult{}, err
	}
	res.CreatedAt = createdAt.Format(time.RFC3339Nano)
	return res, nil
}

// jsonOrEmpty defaults absent or JSON-null JSONB values to "[]", matching the
// column default. Go's nil slice marshals to JSON null, so callers that omit
// the field must not produce a NOT NULL violation.
func jsonOrEmpty(raw []byte) string {
	s := strings.TrimSpace(string(raw))
	if s == "" || s == "null" {
		return "[]"
	}
	return s
}
