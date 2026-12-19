package agent

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"strings"

	"rag/internal/provider"
	"rag/internal/search"
)

const maxTurns = 20

// maxToolResultChars caps the size of any single tool result passed to the LLM.
// Oversized results are truncated with a note so the model knows to request
// the remainder via tool offset parameters.
const maxToolResultChars = 16000

type eventChunk struct {
	Type    string `json:"type"`
	Content string `json:"content"`
}

type eventToolCall struct {
	Type      string         `json:"type"`
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments"`
}

type eventDone struct {
	Type string `json:"type"`
}

type eventError struct {
	Type  string `json:"type"`
	Error string `json:"error"`
}

type Service struct {
	provider provider.ModelProvider
	search   *search.Service
}

func NewService(p provider.ModelProvider, srch *search.Service) *Service {
	return &Service{provider: p, search: srch}
}

func writeEvent(conn net.Conn, v any) {
	out, err := json.Marshal(v)
	if err != nil {
		out, _ = json.Marshal(eventError{Type: "error", Error: "internal marshal error"})
	}
	conn.Write(append(out, '\n'))
}

// readToolResult blocks until the CLI sends back a tool_result line.
func readToolResult(reader *bufio.Reader) (string, error) {
	line, err := reader.ReadBytes('\n')
	if err != nil {
		return "", fmt.Errorf("reading tool result: %w", err)
	}
	var event struct {
		Type    string `json:"type"`
		Content string `json:"content"`
		Error   string `json:"error"`
	}
	if err := json.Unmarshal(bytes.TrimSpace(line), &event); err != nil {
		return "", fmt.Errorf("invalid tool result JSON: %w", err)
	}
	if event.Type == "error" {
		return "", fmt.Errorf("client error: %s", event.Error)
	}
	if event.Type != "tool_result" {
		return "", fmt.Errorf("expected tool_result, got %q", event.Type)
	}
	content := event.Content
	if len(content) > maxToolResultChars {
		content = content[:maxToolResultChars] +
			fmt.Sprintf("\n[Output truncated: showing first %d of %d chars. Only request more if the answer cannot be determined from the above.]",
				maxToolResultChars, len(event.Content))
	}
	return content, nil
}

// RunAgent runs the agentic loop. Tool execution is delegated to the CLI:
// for each tool call the model requests, RAG streams a tool_call event and
// blocks until the CLI sends back a tool_result line, then feeds that result
// to the LLM and continues.
func (s *Service) RunAgent(
	ctx context.Context,
	conn net.Conn,
	messages []provider.Message,
	systemPrompt string,
	tools []provider.ToolDef,
) {
	history := make([]provider.Message, 0, len(messages)+1)
	history = append(history, provider.Message{Role: provider.RoleSystem, Content: systemPrompt})
	history = append(history, messages...)

	// reader is used to receive tool_result responses from the CLI.
	reader := bufio.NewReader(conn)

	for turn := 0; turn < maxTurns; turn++ {
		var assistantText strings.Builder

		toolCalls, err := s.provider.Chat(ctx, history, tools, func(chunk string) {
			assistantText.WriteString(chunk)
			writeEvent(conn, eventChunk{Type: "chunk", Content: chunk})
		})
		if err != nil {
			writeEvent(conn, eventError{Type: "error", Error: err.Error()})
			return
		}

		history = append(history, provider.Message{
			Role:      provider.RoleAssistant,
			Content:   assistantText.String(),
			ToolCalls: toolCalls,
		})

		if len(toolCalls) == 0 {
			writeEvent(conn, eventDone{Type: "done"})
			return
		}

		for _, tc := range toolCalls {
			fmt.Printf("[agent] turn=%d tool=%s args=%v\n", turn, tc.Name, tc.Arguments)
			writeEvent(conn, eventToolCall{
				Type:      "tool_call",
				ID:        tc.ID,
				Name:      tc.Name,
				Arguments: tc.Arguments,
			})

			result, err := readToolResult(reader)
			if err != nil {
				writeEvent(conn, eventError{Type: "error", Error: err.Error()})
				return
			}

			history = append(history, provider.Message{
				Role:       provider.RoleTool,
				Content:    result,
				ToolCallID: tc.ID,
				Name:       tc.Name,
			})
		}
	}

	writeEvent(conn, eventDone{Type: "done"})
}
