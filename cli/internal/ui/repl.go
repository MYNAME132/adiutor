package ui

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/chzyer/readline"

	"ai-cli/internal/agent"
	"ai-cli/internal/session"
)

type Repl struct {
	commands *session.Registry
	agent    agent.IService
}

func NewRepl(commands *session.Registry, a agent.IService) *Repl {
	return &Repl{commands: commands, agent: a}
}

func (r *Repl) Start(ctx context.Context) {
	rl, err := readline.New("")
	if err != nil {
		PrintError(fmt.Sprintf("readline init: %v", err))
		os.Exit(1)
	}
	defer rl.Close()

	for {
		PrintPrompt()

		line, err := rl.Readline()
		if err == readline.ErrInterrupt {
			continue
		}
		if err == io.EOF {
			fmt.Println("\nBye.")
			os.Exit(0)
		}
		if err != nil {
			PrintError(err.Error())
			continue
		}

		input := strings.TrimSpace(line)
		if input == "" {
			continue
		}

		if input == "/exit" || input == "/quit" {
			fmt.Println("\nBye.")
			os.Exit(0)
		}

		handled, err := r.commands.Dispatch(ctx, input)
		if err != nil {
			PrintError(err.Error())
			continue
		}

		if !handled {
			fmt.Fprintln(os.Stdout)
			if err := r.agent.Run(ctx, input, PrintChunk, PrintToolCall, PrintToolResult); err != nil {
				PrintError(err.Error())
			}
			PrintDone()
		}
	}
}
