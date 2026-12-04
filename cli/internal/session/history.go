package session

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/fatih/color"

	"ai-cli/internal/agent"
)

type historyCmd struct {
	agent agent.IService
}

func NewHistoryCommand(a agent.IService) Command { return &historyCmd{agent: a} }

func (c *historyCmd) Name()        string { return "history" }
func (c *historyCmd) Description() string { return "/history [n] — show last N turns of conversation (default 20)" }

func (c *historyCmd) Run(_ context.Context, args string) error {
	n := 20
	if trimmed := strings.TrimSpace(args); trimmed != "" {
		if v, err := strconv.Atoi(trimmed); err == nil {
			n = v
		}
	}

	history := c.agent.GetHistory()
	start := len(history) - n
	if start < 0 {
		start = 0
	}
	slice := history[start:]

	if len(slice) == 0 {
		fmt.Println(color.YellowString("No history yet."))
		return nil
	}

	fmt.Printf("%s\n\n", color.CyanString("Last %d messages:", len(slice)))
	for _, msg := range slice {
		label := color.New(color.Bold).Sprintf("%-10s", string(msg.Role))
		preview := msg.Content
		if len(preview) > 120 {
			preview = preview[:120] + color.HiBlackString("…")
		}
		fmt.Printf("  %s  %s\n", label, preview)
	}
	fmt.Println()
	return nil
}
