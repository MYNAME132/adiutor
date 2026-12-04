package session

import (
	"context"
	"fmt"
	"strings"

	"github.com/fatih/color"

	"ai-cli/internal/rag"
)

type rememberCmd struct {
	host string
	port int
}

func NewRememberCommand(host string, port int) Command { return &rememberCmd{host: host, port: port} }

func (c *rememberCmd) Name()        string { return "remember" }
func (c *rememberCmd) Description() string { return "/remember <text> — save a memory manually" }

func (c *rememberCmd) Run(ctx context.Context, args string) error {
	text := strings.TrimSpace(args)
	if text == "" {
		fmt.Println(color.RedString("Usage: /remember <text>"))
		return nil
	}
	resp, err := rag.Call[rag.MemoryEntry](c.host, c.port, map[string]any{
		"op": "save",
		"entry": map[string]any{
			"type":    "fact",
			"content": text,
			"tags":    []string{},
		},
	})
	if err != nil {
		return err
	}
	if !resp.OK {
		return fmt.Errorf("RAG error: %s", resp.Error)
	}
	fmt.Println(color.GreenString("Memory saved: %q", text))
	return nil
}
