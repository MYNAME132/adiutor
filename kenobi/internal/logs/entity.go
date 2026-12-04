package logs

import "encoding/json"

// LogEntry is an appended conversation turn. context and toolCalls are opaque
// JSON arrays stored as JSONB; they are kept as raw JSON for pass-through.
type LogEntry struct {
	SessionID   string          `json:"sessionId"`
	TurnIndex   int             `json:"turnIndex"`
	Model       string          `json:"model"`
	UserMessage string          `json:"userMessage"`
	Context     json.RawMessage `json:"context"`
	ToolCalls   json.RawMessage `json:"toolCalls"`
	Response    string          `json:"response"`
}

// InsertResult is the subset returned to the caller after an append, matching
// the Bun service's `{id, createdAt}` response.
type InsertResult struct {
	ID        string `json:"id"`
	CreatedAt string `json:"createdAt"`
}
