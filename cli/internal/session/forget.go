package session

import (
	"context"
	"fmt"
	"strings"

	"github.com/fatih/color"

	"ai-cli/internal/rag"
)

type forgetCmd struct {
	host string
	port int
}

func NewForgetCommand(host string, port int) Command { return &forgetCmd{host: host, port: port} }

func (c *forgetCmd) Name()        string { return "forget" }
func (c *forgetCmd) Description() string { return "/forget <id> — delete a memory by its id prefix" }

func (c *forgetCmd) Run(ctx context.Context, args string) error {
	prefix := strings.TrimSpace(args)
	if prefix == "" {
		fmt.Println(color.RedString("Usage: /forget <id>"))
		return nil
	}

	resp, err := rag.Call[[]rag.MemoryEntry](c.host, c.port, map[string]any{"op": "list"})
	if err != nil {
		return err
	}
	if !resp.OK {
		return fmt.Errorf("RAG error: %s", resp.Error)
	}

	all := []rag.MemoryEntry{}
	if resp.Data != nil {
		all = *resp.Data
	}

	var match *rag.MemoryEntry
	for i := range all {
		if strings.HasPrefix(all[i].ID, prefix) {
			match = &all[i]
			break
		}
	}
	if match == nil {
		fmt.Println(color.RedString("No memory found with id starting with %q", prefix))
		return nil
	}

	delResp, err := rag.Call[any](c.host, c.port, map[string]any{"op": "delete", "id": match.ID})
	if err != nil {
		return err
	}
	if !delResp.OK {
		return fmt.Errorf("RAG error: %s", delResp.Error)
	}
	fmt.Println(color.GreenString("Deleted memory: %q", match.Content))
	return nil
}
