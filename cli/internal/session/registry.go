package session

import (
	"context"
	"fmt"
)

type Registry struct {
	commands map[string]Command
}

func NewRegistry() *Registry {
	return &Registry{commands: make(map[string]Command)}
}

func (r *Registry) Register(cmd Command) {
	r.commands[cmd.Name()] = cmd
}

func (r *Registry) Dispatch(ctx context.Context, input string) (bool, error) {
	if len(input) == 0 || input[0] != '/' {
		return false, nil
	}

	rest := input[1:]
	name, args := rest, ""
	for i, ch := range rest {
		if ch == ' ' {
			name = rest[:i]
			args = rest[i+1:]
			break
		}
	}

	cmd, ok := r.commands[name]
	if !ok {
		fmt.Printf("Unknown command: /%s. Type /help for available commands.\n", name)
		return true, nil
	}

	return true, cmd.Run(ctx, args)
}

func (r *Registry) ListAll() []Command {
	all := make([]Command, 0, len(r.commands))
	for _, cmd := range r.commands {
		all = append(all, cmd)
	}
	return all
}
