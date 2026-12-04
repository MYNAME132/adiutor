package tools

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

type bashTool struct{}

func NewBashTool() Tool { return &bashTool{} }

func (b *bashTool) Name() string        { return "bash_exec" }
func (b *bashTool) Description() string { return "Execute a shell command and return its stdout and stderr." }
func (b *bashTool) Parameters() JSONSchema {
	return JSONSchema{
		Type: "object",
		Properties: map[string]JSONSchemaProperty{
			"command": {Type: "string", Description: "The shell command to run"},
		},
		Required: []string{"command"},
	}
}

func (b *bashTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	cmd, _ := args["command"].(string)
	if cmd == "" {
		return "error: missing command argument", nil
	}

	timeoutCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	var stdout, stderr bytes.Buffer
	c := exec.CommandContext(timeoutCtx, "sh", "-c", cmd)
	c.Stdout = &stdout
	c.Stderr = &stderr
	_ = c.Run()

	out := strings.TrimSpace(stdout.String())
	errStr := strings.TrimSpace(stderr.String())

	if out != "" && errStr != "" {
		return fmt.Sprintf("stdout:\n%s\nstderr:\n%s", out, errStr), nil
	}
	if out != "" {
		return out, nil
	}
	if errStr != "" {
		return errStr, nil
	}
	return "(no output)", nil
}
