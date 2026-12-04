package session

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/fatih/color"

	"ai-cli/internal/agent"
	"ai-cli/internal/rag"
)

type fileCmd struct {
	agent agent.IService
}

func NewFileCommand(a agent.IService) Command { return &fileCmd{agent: a} }

func (c *fileCmd) Name()        string { return "file" }
func (c *fileCmd) Description() string { return "/file <path> — inject file contents into the conversation" }

func (c *fileCmd) Run(_ context.Context, args string) error {
	path := strings.TrimSpace(args)
	if path == "" {
		fmt.Println(color.RedString("Usage: /file <path>"))
		return nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Println(color.RedString("Could not read file: %s", path))
		return nil
	}

	c.agent.AddToHistory(rag.Message{
		Role:    rag.RoleUser,
		Content: fmt.Sprintf("Here is the file `%s`:\n```\n%s\n```", path, string(data)),
	})
	fmt.Println(color.GreenString("Injected %s (%d chars)", path, len(data)))
	return nil
}
