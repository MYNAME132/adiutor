package logs

import "encoding/json"

// ToolCall is a single tool invocation within a turn, stored in the tool_calls table.
type ToolCall struct {
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments"`
	Result    string         `json:"result"`
}

// LogEntry is an appended conversation turn. context is an opaque JSONB array
// kept as raw JSON for pass-through. ToolCalls are written to a separate table.
type LogEntry struct {
	SessionID   string          `json:"sessionId"`
	TurnIndex   int             `json:"turnIndex"`
	Model       string          `json:"model"`
	UserMessage string          `json:"userMessage"`
	Context     json.RawMessage `json:"context"`
	ToolCalls   []ToolCall      `json:"toolCalls"`
	Response    string          `json:"response"`
}

// InsertResult is the subset returned to the caller after an append, matching
// the Bun service's `{id, createdAt}` response.
type InsertResult struct {
	ID        string `json:"id"`
	CreatedAt string `json:"createdAt"`
}
