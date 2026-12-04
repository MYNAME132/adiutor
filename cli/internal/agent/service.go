package agent

import (
	"context"
	"encoding/json"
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

func (s *Service) Run(
	ctx context.Context,
	userInput string,
	onChunk func(string),
	onToolCall func(id, name string, args map[string]any),
	onToolResult func(id, name, content string),
) error {
	turnIndex := s.turnIndex
	s.turnIndex++

	s.history = append(s.history, rag.Message{Role: rag.RoleUser, Content: userInput})

	toolDefs, err := buildToolDefs(s.toolRegistry.ListAll())
	if err != nil {
		return err
	}

	var fullResponse string
	captureChunk := func(text string) {
		fullResponse += text
		onChunk(text)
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
	}, captureChunk, onToolCall, onToolResult, executeTool)
	if err != nil {
		return err
	}

	s.history = append(s.history, rag.Message{Role: rag.RoleAssistant, Content: fullResponse})

	go func() {
		_, _ = rag.Call[any](s.host, s.port, map[string]any{
			"op":           "extract",
			"userMsg":      userInput,
			"assistantMsg": fullResponse,
		})
	}()

	go func() {
		toolCallsJSON, _ := json.Marshal([]any{})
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
