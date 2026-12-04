package session

import (
	"context"
	"fmt"
	"strings"

	"github.com/fatih/color"

	"ai-cli/internal/rag"
	"ai-cli/internal/tools"
)

type statusCmd struct {
	ragHost  string
	ragPort  int
	registry *tools.Registry
}

func NewStatusCommand(ragHost string, ragPort int, r *tools.Registry) Command {
	return &statusCmd{ragHost: ragHost, ragPort: ragPort, registry: r}
}

func (c *statusCmd) Name()        string { return "status" }
func (c *statusCmd) Description() string { return "/status — show RAG connectivity, memory, and tool counts" }

func (c *statusCmd) Run(ctx context.Context, _ string) error {
	ragAddr := fmt.Sprintf("%s:%d", c.ragHost, c.ragPort)

	ragStatus := checkRAGHealth(c.ragHost, c.ragPort)

	all := c.registry.ListAll()
	mcpCount := 0
	for _, t := range all {
		if strings.Contains(t.Name(), "__") {
			mcpCount++
		}
	}

	memCount := 0
	resp, err := rag.Call[[]rag.MemoryEntry](c.ragHost, c.ragPort, map[string]any{"op": "list"})
	if err == nil && resp.OK && resp.Data != nil {
		memCount = len(*resp.Data)
	}

	fmt.Printf("%s\n\n", color.CyanString("Status"))
	fmt.Printf("  RAG       %s  %s\n", ragStatus, color.HiBlackString(ragAddr))
	fmt.Printf("  Memory    %s entries\n", color.WhiteString("%d", memCount))
	fmt.Printf("  Tools     %s total  (%d via MCP)\n", color.WhiteString("%d", len(all)), mcpCount)
	fmt.Println()
	return nil
}

func checkRAGHealth(host string, port int) string {
	resp, err := rag.Call[map[string]string](host, port, map[string]any{"op": "health"})
	if err != nil {
		return color.RedString("unreachable")
	}
	if !resp.OK || resp.Data == nil {
		return color.RedString("error")
	}
	data := *resp.Data
	if data["status"] == "ok" {
		return color.GreenString("ok")
	}
	var degraded []string
	for k, v := range data {
		if k != "status" && v != "ok" {
			degraded = append(degraded, k)
		}
	}
	return color.YellowString("degraded (%s)", strings.Join(degraded, ", "))
}
