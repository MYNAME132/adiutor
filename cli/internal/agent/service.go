package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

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

	executeTool := func(ctx context.Context, name string, args map[string]any) (string, error) {
		t := s.toolRegistry.Lookup(name)
		if t == nil {
			return fmt.Sprintf("error: unknown tool %q", name), nil
		}
		return t.Execute(ctx, args)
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
