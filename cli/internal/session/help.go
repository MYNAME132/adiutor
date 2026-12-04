package session

import (
	"context"
	"fmt"

	"github.com/fatih/color"
)

type helpCmd struct {
	registry *Registry
}

func NewHelpCommand(r *Registry) Command { return &helpCmd{registry: r} }

func (c *helpCmd) Name()        string { return "help" }
func (c *helpCmd) Description() string { return "/help — list available slash commands" }

func (c *helpCmd) Run(_ context.Context, _ string) error {
	cmds := c.registry.ListAll()
	fmt.Println(color.CyanString("\nAvailable commands:\n"))
	for _, cmd := range cmds {
		name := fmt.Sprintf("%-14s", "/"+cmd.Name())
		fmt.Printf("  %s  %s\n", color.GreenString(name), cmd.Description())
	}
	fmt.Println()
	return nil
}
