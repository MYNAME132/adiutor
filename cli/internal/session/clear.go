package session

import (
	"context"
	"fmt"

	"github.com/fatih/color"

	"ai-cli/internal/agent"
)

type clearCmd struct {
	agent agent.IService
}

func NewClearCommand(a agent.IService) Command { return &clearCmd{agent: a} }

func (c *clearCmd) Name()        string { return "clear" }
func (c *clearCmd) Description() string { return "/clear — reset conversation history (memories are kept)" }

func (c *clearCmd) Run(_ context.Context, _ string) error {
	c.agent.ClearHistory()
	fmt.Println(color.YellowString("Conversation cleared."))
	return nil
}
