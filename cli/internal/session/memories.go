package session

import (
	"context"
	"fmt"

	"github.com/fatih/color"

	"ai-cli/internal/rag"
)

type memoriesCmd struct {
	host string
	port int
}

func NewMemoriesCommand(host string, port int) Command { return &memoriesCmd{host: host, port: port} }

func (c *memoriesCmd) Name()        string { return "memories" }
func (c *memoriesCmd) Description() string { return "/memories — list all saved memories" }

func (c *memoriesCmd) Run(ctx context.Context, _ string) error {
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

	if len(all) == 0 {
		fmt.Println(color.YellowString("No memories saved yet."))
		return nil
	}
	fmt.Printf("%s\n\n", color.CyanString("%d memories:", len(all)))
	for _, m := range all {
		id := color.HiBlackString(m.ID[:8])
		typ := color.YellowString(m.Type)
		fmt.Printf("  %s  [%s]  %s\n", id, typ, m.Content)
	}
	fmt.Println()
	return nil
}
