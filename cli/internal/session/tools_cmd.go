package session

import (
	"context"
	"fmt"
	"strings"

	"github.com/fatih/color"

	"ai-cli/internal/tools"
)

type toolsCmd struct {
	registry *tools.Registry
}

func NewToolsCommand(r *tools.Registry) Command { return &toolsCmd{registry: r} }

func (c *toolsCmd) Name()        string { return "tools" }
func (c *toolsCmd) Description() string { return "/tools — list all tools the model can call" }

func (c *toolsCmd) Run(_ context.Context, _ string) error {
	all := c.registry.ListAll()
	if len(all) == 0 {
		fmt.Println(color.YellowString("No tools registered."))
		return nil
	}
	fmt.Printf("%s\n\n", color.CyanString("%d tools:", len(all)))
	for _, t := range all {
		var source string
		if strings.Contains(t.Name(), "__") {
			source = color.HiBlackString("[mcp]    ")
		} else {
			source = color.HiBlackString("[builtin]")
		}
		name := color.GreenString("%-22s", t.Name())
		fmt.Printf("  %s  %s  %s\n", source, name, t.Description())
	}
	fmt.Println()
	return nil
}
