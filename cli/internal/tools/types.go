package tools

import "context"

type JSONSchemaProperty struct {
	Type        string `json:"type"`
	Description string `json:"description,omitempty"`
}

type JSONSchema struct {
	Type       string                        `json:"type"`
	Properties map[string]JSONSchemaProperty `json:"properties,omitempty"`
	Required   []string                      `json:"required,omitempty"`
}

type ToolCall struct {
	ID   string
	Name string
	Args map[string]any
}

type Tool interface {
	Name()        string
	Description() string
	Parameters()  JSONSchema
	Execute(ctx context.Context, args map[string]any) (string, error)
}
