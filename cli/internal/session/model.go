package session

import (
	"context"
	"fmt"
	"strings"

	"github.com/fatih/color"

	"ai-cli/internal/rag"
)

var modelAliases = map[string]string{
	"7b":  "qwen2.5-coder:7b-instruct",
	"14b": "qwen2.5-coder:14b-instruct",
}

type modelCmd struct {
	host string
	port int
}

func NewModelCommand(host string, port int) Command { return &modelCmd{host: host, port: port} }

func (c *modelCmd) Name()        string { return "model" }
func (c *modelCmd) Description() string { return "/model [7b|14b] — show or switch the active model" }

func (c *modelCmd) Run(_ context.Context, args string) error {
	args = strings.TrimSpace(args)

	if args == "" {
		resp, err := rag.Call[map[string]string](c.host, c.port, map[string]any{"op": "get_model"})
		if err != nil {
			return err
		}
		if !resp.OK {
			return fmt.Errorf("RAG error: %s", resp.Error)
		}
		model := ""
		if resp.Data != nil {
			model = (*resp.Data)["model"]
		}
		fmt.Println(color.CyanString("current model: %s", model))
		return nil
	}

	fullName, ok := modelAliases[args]
	if !ok {
		keys := make([]string, 0, len(modelAliases))
		for k := range modelAliases {
			keys = append(keys, k)
		}
		return fmt.Errorf("unknown model %q — valid keys: %s", args, strings.Join(keys, ", "))
	}

	resp, err := rag.Call[map[string]string](c.host, c.port, map[string]any{
		"op":    "set_model",
		"model": fullName,
	})
	if err != nil {
		return err
	}
	if !resp.OK {
		return fmt.Errorf("RAG error: %s", resp.Error)
	}
	fmt.Println(color.GreenString("model switched to %s (%s)", args, fullName))
	return nil
}
