package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"ai-cli/internal/rag"
	"ai-cli/internal/tools"
)

type IService interface {
	Run(ctx context.Context, input string, onChunk func(string), onToolCall func(id, name string, args map[string]any), onToolResult func(id, name, content string)) error
	ClearHistory()
	GetHistory() []rag.Message
	AddToHistory(msg rag.Message)
}

type Service struct {
	host         string
	port         int
	toolRegistry *tools.Registry
	sessionID    string
	history      []rag.Message
	turnIndex    int
}

func NewService(host string, port int, tr *tools.Registry, sessionID string) *Service {
	return &Service{
		host:         host,
		port:         port,
		toolRegistry: tr,
		sessionID:    sessionID,
	}
}

func (s *Service) ClearHistory() {
	s.history = s.history[:0]
}

func (s *Service) GetHistory() []rag.Message {
	return s.history
}

func (s *Service) AddToHistory(msg rag.Message) {
	s.history = append(s.history, msg)
}

// toolResultRecord holds the result of a completed tool call during streaming.
type toolResultRecord struct {
	toolCallID string
	name       string
	content    string
}

// agentRound captures one LLM→tool_calls→results cycle within the agentic loop.
// A round is "complete" when len(calls) == len(results), meaning every tool call
// that was dispatched received a result before the next LLM turn began.
type agentRound struct {
	text    string
	calls   []rag.ToolCall
	results []toolResultRecord
}

// appendRoundsToHistory converts completed agentRounds into proper alternating
// assistant / tool messages and appends them to the given history slice.
func appendRoundsToHistory(history []rag.Message, rounds []agentRound) []rag.Message {
	for _, r := range rounds {
		history = append(history, rag.Message{
			Role:      rag.RoleAssistant,
			Content:   r.text,
			ToolCalls: r.calls,
		})
		for _, res := range r.results {
			history = append(history, rag.Message{
				Role:       rag.RoleTool,
				Content:    res.content,
				ToolCallID: res.toolCallID,
				Name:       res.name,
			})
		}
	}
	return history
}

func (s *Service) Run(
	ctx context.Context,
	userInput string,
	onChunk func(string),
	onToolCall func(id, name string, args map[string]any),
	onToolResult func(id, name, content string),
) error {
	turnIndex := s.turnIndex
	s.turnIndex++

	if len(s.history) > 0 && s.history[len(s.history)-1].Role == rag.RoleUser {
		s.history[len(s.history)-1].Content += "\n\n" + userInput
	} else {
		s.history = append(s.history, rag.Message{Role: rag.RoleUser, Content: userInput})
	}

	toolDefs, err := buildToolDefs(s.toolRegistry.ListAll())
	if err != nil {
		return err
	}

	var (
		fullResponse string
		rounds       []agentRound
		current      agentRound
	)

	captureChunk := func(text string) {
		// When a new chunk arrives after a complete tool round, commit that round
		// and start tracking the next one.
		if len(current.calls) > 0 && len(current.results) == len(current.calls) {
			rounds = append(rounds, current)
			current = agentRound{}
		}
		fullResponse += text
		current.text += text
		onChunk(text)
	}

	captureToolCall := func(id, name string, args map[string]any) {
		current.calls = append(current.calls, rag.ToolCall{ID: id, Name: name, Arguments: args})
		onToolCall(id, name, args)
	}

	captureToolResult := func(id, name, content string) {
		current.results = append(current.results, toolResultRecord{toolCallID: id, name: name, content: content})
		onToolResult(id, name, content)
	}

	// fileNextOffsets tracks the next auto-advance offset per file path within
	// this single agent turn. Resets to empty on each Run() call so the next
	// user message always starts fresh from the top of any file.
	// A value of -1 means the file was fully delivered — block further reads.
	fileNextOffsets := map[string]int{}

	executeTool := func(ctx context.Context, name string, args map[string]any) (string, error) {
		overrideNote := ""
		if name == "read_file" {
			path, _ := args["path"].(string)
			if path != "" {
				normPath := absPath(path)
				if next, ok := fileNextOffsets[normPath]; ok {
					if next < 0 {
						// File was fully delivered this turn — stop the model looping back.
						return "[File already fully read. All chunks have been delivered.]", nil
					}
					// The model is re-requesting an already-delivered offset. Force-advance
					// to the tracked position and tell the model so its context stays consistent.
					overrideNote = fmt.Sprintf("[Previously read content skipped. Resuming from offset %d.]\n", next)
					args["offset"] = float64(next)
				}
			}
		}

		t := s.toolRegistry.Lookup(name)
		if t == nil {
			return fmt.Sprintf("error: unknown tool %q", name), nil
		}
		result, err := t.Execute(ctx, args)

		if name == "read_file" && err == nil {
			path, _ := args["path"].(string)
			if path != "" {
				normPath := absPath(path)
				if next := extractNextOffset(result); next > 0 {
					fileNextOffsets[normPath] = next
				} else {
					fileNextOffsets[normPath] = -1 // fully read — block re-reads this turn
				}
			}
		}

		if overrideNote != "" {
			result = overrideNote + result
		}
		return result, err
	}

	err = rag.StreamAgent(ctx, s.host, s.port, map[string]any{
		"op":        "agent",
		"sessionId": s.sessionID,
		"messages":  s.history,
		"tools":     toolDefs,
	}, captureChunk, captureToolCall, captureToolResult, executeTool)

	if err != nil {
		if !errors.Is(err, context.Canceled) {
			s.history = s.history[:len(s.history)-1]
			return err
		}
		// On ESC: commit current round if all dispatched calls have results, then
		// append tool call history so the next instruction has full context.
		if len(current.calls) > 0 && len(current.results) == len(current.calls) {
			rounds = append(rounds, current)
		}
		s.history = appendRoundsToHistory(s.history, rounds)
		return err
	}

	// If the LLM gave an empty final response, captureChunk never fired to commit
	// the last tool-call round. Commit it now before building history/log.
	if len(current.calls) > 0 && len(current.results) == len(current.calls) {
		rounds = append(rounds, current)
		current = agentRound{}
	}

	// On success: append intermediate tool-call rounds, then the final assistant
	// text (current.text = last round's response which had no tool calls).
	s.history = appendRoundsToHistory(s.history, rounds)
	s.history = append(s.history, rag.Message{Role: rag.RoleAssistant, Content: current.text})

	var tcLogs []toolCallLog
	for _, r := range rounds {
		resultByID := make(map[string]string, len(r.results))
		for _, res := range r.results {
			resultByID[res.toolCallID] = res.content
		}
		for _, tc := range r.calls {
			tcLogs = append(tcLogs, toolCallLog{
				Name:      tc.Name,
				Arguments: tc.Arguments,
				Result:    resultByID[tc.ID],
			})
		}
	}
	toolCallsJSON, _ := json.Marshal(tcLogs)
	if len(tcLogs) == 0 {
		toolCallsJSON = []byte("[]")
	}

	go func() {
		_, _ = rag.Call[any](s.host, s.port, map[string]any{
			"op":           "extract",
			"sessionId":    s.sessionID,
			"userMsg":      userInput,
			"assistantMsg": fullResponse,
		})
	}()

	go func() {
		_, _ = rag.Call[any](s.host, s.port, map[string]any{
			"op": "log",
			"entry": map[string]any{
				"sessionId":   s.sessionID,
				"turnIndex":   turnIndex,
				"model":       "",
				"userMessage": userInput,
				"context":     json.RawMessage("[]"),
				"toolCalls":   json.RawMessage(toolCallsJSON),
				"response":    fullResponse,
			},
		})
	}()

	return nil
}

type toolCallLog struct {
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments"`
	Result    string         `json:"result"`
}

// absPath returns the absolute form of path, falling back to the original on error.
// Used to normalise keys in fileNextOffsets so relative and absolute paths for the
// same file don't create duplicate entries.
func absPath(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	return abs
}

// extractNextOffset parses the auto-advance offset out of a read_file chunk
// note of the form "…Next offset=NNNN.]". Returns 0 if no note is present
// (meaning the file was returned in full or we reached the last chunk).
func extractNextOffset(result string) int {
	const marker = "Next offset="
	idx := strings.LastIndex(result, marker)
	if idx < 0 {
		return 0
	}
	rest := result[idx+len(marker):]
	end := 0
	for end < len(rest) && rest[end] >= '0' && rest[end] <= '9' {
		end++
	}
	if end == 0 {
		return 0
	}
	n, _ := strconv.Atoi(rest[:end])
	return n
}

func buildToolDefs(ts []tools.Tool) ([]rag.ToolDef, error) {
	defs := make([]rag.ToolDef, 0, len(ts))
	for _, t := range ts {
		paramBytes, err := json.Marshal(t.Parameters())
		if err != nil {
			return nil, err
		}
		var params map[string]any
		if err := json.Unmarshal(paramBytes, &params); err != nil {
			return nil, err
		}
		defs = append(defs, rag.ToolDef{
			Name:        t.Name(),
			Description: t.Description(),
			Parameters:  params,
		})
	}
	return defs, nil
}
