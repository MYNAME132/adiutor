package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	ollamaapi "github.com/ollama/ollama/api"
)

type OllamaProvider struct {
	host   string
	model  string
	numCtx int
	client *ollamaapi.Client
}

func NewOllamaProvider(host, model string, numCtx int) (*OllamaProvider, error) {
	u, err := url.Parse(host)
	if err != nil {
		return nil, fmt.Errorf("invalid ollama host %q: %w", host, err)
	}
	if numCtx <= 0 {
		numCtx = 8192
	}
	return &OllamaProvider{
		host:   host,
		model:  model,
		numCtx: numCtx,
		client: ollamaapi.NewClient(u, http.DefaultClient),
	}, nil
}

func (p *OllamaProvider) Model() string { return p.model }

func (p *OllamaProvider) SetModel(model, host string) {
	p.model = model
	if host != "" && host != p.host {
		p.host = host
		u, err := url.Parse(host)
		if err == nil {
			p.client = ollamaapi.NewClient(u, http.DefaultClient)
		}
	}
}

func (p *OllamaProvider) Chat(
	ctx context.Context,
	messages []Message,
	ts []ToolDef,
	onChunk func(string),
) ([]ToolCall, error) {
	apiMessages := make([]ollamaapi.Message, 0, len(messages))
	for _, m := range messages {
		apiMsg := ollamaapi.Message{
			Role:    string(m.Role),
			Content: m.Content,
		}
		if len(m.ToolCalls) > 0 {
			apiMsg.ToolCalls = make([]ollamaapi.ToolCall, 0, len(m.ToolCalls))
			for _, tc := range m.ToolCalls {
				apiMsg.ToolCalls = append(apiMsg.ToolCalls, ollamaapi.ToolCall{
					Function: ollamaapi.ToolCallFunction{
						Name:      tc.Name,
						Arguments: ollamaapi.ToolCallFunctionArguments(tc.Arguments),
					},
				})
			}
		}
		apiMessages = append(apiMessages, apiMsg)
	}

	apiTools, err := buildAPITools(ts)
	if err != nil {
		return nil, err
	}

	var (
		collected []ToolCall
		fullText  string
	)

	stream := true
	req := &ollamaapi.ChatRequest{
		Model:    p.model,
		Messages: apiMessages,
		Tools:    apiTools,
		Stream:   &stream,
		Options:  map[string]interface{}{"num_ctx": p.numCtx},
	}

	err = p.client.Chat(ctx, req, func(resp ollamaapi.ChatResponse) error {
		if resp.Message.Content != "" {
			fullText += resp.Message.Content
			onChunk(resp.Message.Content)
		}
		for _, tc := range resp.Message.ToolCalls {
			collected = append(collected, ToolCall{
				ID:        fmt.Sprintf("%s-%d", tc.Function.Name, time.Now().UnixMilli()),
				Name:      tc.Function.Name,
				Arguments: map[string]any(tc.Function.Arguments),
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	if len(collected) == 0 && len(ts) > 0 {
		return parseTextToolCalls(fullText), nil
	}
	return collected, nil
}

func buildAPITools(ts []ToolDef) (ollamaapi.Tools, error) {
	result := make(ollamaapi.Tools, 0, len(ts))
	for _, t := range ts {
		var apiTool ollamaapi.Tool
		apiTool.Type = "function"
		apiTool.Function.Name = t.Name
		apiTool.Function.Description = t.Description

		paramBytes, err := json.Marshal(t.Parameters)
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(paramBytes, &apiTool.Function.Parameters); err != nil {
			return nil, err
		}

		result = append(result, apiTool)
	}
	return result, nil
}

func parseTextToolCalls(text string) []ToolCall {
	var calls []ToolCall
	i := 0
	for i < len(text) {
		if text[i] != '{' {
			i++
			continue
		}
		depth, inString, escaped := 0, false, false
		j := i
		for j < len(text) {
			ch := text[j]
			if escaped {
				escaped = false
				j++
				continue
			}
			if ch == '\\' && inString {
				escaped = true
				j++
				continue
			}
			if ch == '"' {
				inString = !inString
				j++
				continue
			}
			if !inString {
				if ch == '{' {
					depth++
				} else if ch == '}' {
					depth--
					if depth == 0 {
						break
					}
				}
			}
			j++
		}
		candidate := text[i : j+1]
		var parsed map[string]json.RawMessage
		if err := json.Unmarshal([]byte(candidate), &parsed); err == nil {
			var name string
			var argsRaw json.RawMessage
			if err := json.Unmarshal(parsed["name"], &name); err == nil {
				if raw, ok := parsed["arguments"]; ok {
					argsRaw = raw
				}
			}
			if name != "" && argsRaw != nil {
				var args map[string]any
				if err := json.Unmarshal(argsRaw, &args); err == nil {
					calls = append(calls, ToolCall{
						ID:        fmt.Sprintf("%s-%d", name, time.Now().UnixMilli()),
						Name:      name,
						Arguments: args,
					})
				}
			}
		}
		i = j + 1
	}
	return calls
}
