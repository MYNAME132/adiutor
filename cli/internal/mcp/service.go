package mcp

import (
	"context"
	"fmt"
	"strings"

	mcpclient "github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/mcp"

	"ai-cli/internal/config"
	"ai-cli/internal/tools"
)

type Service struct {
	registry *tools.Registry
}

func NewService(registry *tools.Registry) *Service {
	return &Service{registry: registry}
}

func (s *Service) LoadAll(ctx context.Context, cfg config.AppConfig) {
	for _, srv := range cfg.McpServers {
		if err := s.loadServer(ctx, srv); err != nil {
			fmt.Printf("  MCP: failed to load %q: %v\n", srv.Name, err)
		} else {
			fmt.Printf("  MCP: loaded %q\n", srv.Name)
		}
	}
}

func (s *Service) loadServer(ctx context.Context, srv config.McpServerConfig) error {
	envSlice := make([]string, 0, len(srv.Env))
	for k, v := range srv.Env {
		envSlice = append(envSlice, k+"="+v)
	}

	c, err := mcpclient.NewStdioMCPClient(srv.Command, envSlice, srv.Args...)
	if err != nil {
		return fmt.Errorf("create stdio client: %w", err)
	}

	initReq := mcp.InitializeRequest{}
	initReq.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
	initReq.Params.ClientInfo = mcp.Implementation{Name: "ai-cli", Version: "1.0.0"}
	if _, err = c.Initialize(ctx, initReq); err != nil {
		return fmt.Errorf("initialize: %w", err)
	}

	listResp, err := c.ListTools(ctx, mcp.ListToolsRequest{})
	if err != nil {
		return fmt.Errorf("list tools: %w", err)
	}

	serverName := srv.Name
	for _, t := range listResp.Tools {
		tool := newMCPTool(c, serverName, t)
		s.registry.Register(tool)
	}
	return nil
}

type mcpTool struct {
	client   *mcpclient.Client
	fullName string
	desc     string
	params   tools.JSONSchema
	rawName  string
}

func newMCPTool(c *mcpclient.Client, serverName string, t mcp.Tool) tools.Tool {
	schema := tools.JSONSchema{Type: "object"}
	if t.InputSchema.Type != "" {
		schema.Type = t.InputSchema.Type
	}
	schema.Required = t.InputSchema.Required

	for k, v := range t.InputSchema.Properties {
		if m, ok := v.(map[string]any); ok {
			prop := tools.JSONSchemaProperty{}
			if typ, ok := m["type"].(string); ok {
				prop.Type = typ
			}
			if desc, ok := m["description"].(string); ok {
				prop.Description = desc
			}
			if schema.Properties == nil {
				schema.Properties = make(map[string]tools.JSONSchemaProperty)
			}
			schema.Properties[k] = prop
		}
	}

	return &mcpTool{
		client:   c,
		fullName: serverName + "__" + t.Name,
		desc:     t.Description,
		params:   schema,
		rawName:  t.Name,
	}
}

func (t *mcpTool) Name() string              { return t.fullName }
func (t *mcpTool) Description() string       { return t.desc }
func (t *mcpTool) Parameters() tools.JSONSchema { return t.params }

func (t *mcpTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	req := mcp.CallToolRequest{}
	req.Params.Name = t.rawName
	req.Params.Arguments = args

	result, err := t.client.CallTool(ctx, req)
	if err != nil {
		return "", err
	}

	var parts []string
	for _, c := range result.Content {
		if tc, ok := c.(mcp.TextContent); ok {
			parts = append(parts, tc.Text)
		}
	}
	return strings.Join(parts, "\n"), nil
}
