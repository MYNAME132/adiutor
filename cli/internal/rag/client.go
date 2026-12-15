package rag

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"time"
)

type Role string

const (
	RoleSystem    Role = "system"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
	RoleTool      Role = "tool"
)

type Message struct {
	Role       Role       `json:"role"`
	Content    string     `json:"content"`
	ToolCallID string     `json:"toolCallId,omitempty"`
	Name       string     `json:"name,omitempty"`
	ToolCalls  []ToolCall `json:"toolCalls,omitempty"`
}

type ToolCall struct {
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments"`
}

type ToolDef struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
}

type MemoryEntry struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"`
	Content   string    `json:"content"`
	Tags      []string  `json:"tags"`
	CreatedAt time.Time `json:"createdAt"`
}

type Response[T any] struct {
	OK    bool   `json:"ok"`
	Data  *T     `json:"data,omitempty"`
	Error string `json:"error,omitempty"`
}

func Call[T any](host string, port int, request map[string]any) (Response[T], error) {
	conn, err := net.Dial("tcp", fmt.Sprintf("%s:%d", host, port))
	if err != nil {
		return Response[T]{}, err
	}
	defer conn.Close()

	payload, err := json.Marshal(request)
	if err != nil {
		return Response[T]{}, err
	}

	if _, err = fmt.Fprintf(conn, "%s\n", payload); err != nil {
		return Response[T]{}, err
	}

	scanner := bufio.NewScanner(conn)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return Response[T]{}, err
		}
		return Response[T]{}, fmt.Errorf("RAG socket closed without a response")
	}

	var resp Response[T]
	if err := json.Unmarshal(scanner.Bytes(), &resp); err != nil {
		return Response[T]{}, fmt.Errorf("invalid JSON from RAG server: %w", err)
	}
	return resp, nil
}

// StreamChat sends a "chat" request and reads the streaming response. Each
// text chunk is delivered to onChunk as it arrives. Returns the final tool
// calls (empty slice when the model produced a text response).
func StreamChat(host string, port int, request map[string]any, onChunk func(string)) ([]ToolCall, error) {
	conn, err := net.Dial("tcp", fmt.Sprintf("%s:%d", host, port))
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	payload, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}

	if _, err = fmt.Fprintf(conn, "%s\n", payload); err != nil {
		return nil, err
	}

	// Use a 4 MB scanner buffer to handle large responses.
	scanner := bufio.NewScanner(conn)
	buf := make([]byte, 4*1024*1024)
	scanner.Buffer(buf, cap(buf))

	for scanner.Scan() {
		var line struct {
			// streaming fields
			Type      string     `json:"type"`
			Content   string     `json:"content,omitempty"`
			ToolCalls []ToolCall `json:"toolCalls,omitempty"`
			// fallback: old-style single-response envelope
			OK    *bool  `json:"ok"`
			Error string `json:"error,omitempty"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &line); err != nil {
			return nil, fmt.Errorf("invalid stream JSON: %w", err)
		}
		if line.Type == "" && line.OK != nil && !*line.OK {
			return nil, fmt.Errorf("RAG error: %s", line.Error)
		}
		switch line.Type {
		case "chunk":
			onChunk(line.Content)
		case "done":
			if line.ToolCalls == nil {
				return []ToolCall{}, nil
			}
			return line.ToolCalls, nil
		case "error":
			return nil, fmt.Errorf("RAG error: %s", line.Error)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return nil, fmt.Errorf("stream ended without done signal")
}

// StreamAgent sends an "agent" request and drives the bidirectional agentic
// loop. Text chunks are delivered to onChunk. When the RAG streams a
// tool_call event, StreamAgent executes it locally via executeTool, delivers
// the display callbacks, and writes the tool_result back to the RAG so the
// loop can continue. Terminates when the RAG sends "done" or "error".
func StreamAgent(
	ctx context.Context,
	host string,
	port int,
	request map[string]any,
	onChunk func(string),
	onToolCall func(id, name string, args map[string]any),
	onToolResult func(id, name, content string),
	executeTool func(ctx context.Context, name string, args map[string]any) (string, error),
) error {
	conn, err := net.Dial("tcp", fmt.Sprintf("%s:%d", host, port))
	if err != nil {
		return err
	}
	defer conn.Close()

	connClosed := make(chan struct{})
	defer close(connClosed)
	go func() {
		select {
		case <-ctx.Done():
			conn.Close()
		case <-connClosed:
		}
	}()

	payload, err := json.Marshal(request)
	if err != nil {
		return err
	}

	if _, err = fmt.Fprintf(conn, "%s\n", payload); err != nil {
		return err
	}

	scanner := bufio.NewScanner(conn)
	buf := make([]byte, 4*1024*1024)
	scanner.Buffer(buf, cap(buf))

	for scanner.Scan() {
		var event struct {
			Type      string         `json:"type"`
			Content   string         `json:"content,omitempty"`
			ID        string         `json:"id,omitempty"`
			Name      string         `json:"name,omitempty"`
			Arguments map[string]any `json:"arguments,omitempty"`
			Error     string         `json:"error,omitempty"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			return fmt.Errorf("invalid stream JSON: %w", err)
		}
		switch event.Type {
		case "chunk":
			onChunk(event.Content)
		case "tool_call":
			onToolCall(event.ID, event.Name, event.Arguments)
			result, execErr := executeTool(ctx, event.Name, event.Arguments)
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if execErr != nil {
				result = fmt.Sprintf("error: %v", execErr)
			}
			onToolResult(event.ID, event.Name, result)
			resultLine, _ := json.Marshal(map[string]any{
				"type":    "tool_result",
				"id":      event.ID,
				"content": result,
			})
			fmt.Fprintf(conn, "%s\n", resultLine)
		case "done":
			return nil
		case "error":
			return fmt.Errorf("RAG error: %s", event.Error)
		}
	}

	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return fmt.Errorf("agent stream ended without done signal")
}
