package ui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"syscall"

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
			turnCtx, cancel := context.WithCancel(ctx)

			// readline exits raw mode after each Readline() call (defer in
			// operation.Runes). Re-enter raw mode so ESC arrives immediately
			// as a byte rather than being buffered until Enter.
			rawState, rawErr := readline.MakeRaw(readline.GetStdin())
			stopWatch := make(chan struct{})
			if rawErr == nil {
				go watchForESC(stopWatch, cancel)
			}

			fmt.Fprintln(os.Stdout)
			runErr := r.agent.Run(turnCtx, input, PrintChunk, PrintToolCall, PrintToolResult)
			cancel()
			close(stopWatch)
			if rawErr == nil {
				readline.Restore(readline.GetStdin(), rawState)
			}

			if runErr != nil {
				if errors.Is(runErr, context.Canceled) {
					PrintInterrupted()
				} else {
					PrintError(runErr.Error())
				}
			} else {
				PrintDone()
			}
		}
	}
}

// watchForESC polls stdin every 100 ms for an ESC byte (0x1b). When found it
// cancels the current agent turn. syscall.Select is used instead of
// os.File.SetReadDeadline because the latter is a no-op on regular fds.
func watchForESC(stop <-chan struct{}, cancel context.CancelFunc) {
	buf := make([]byte, 1)
	for {
		select {
		case <-stop:
			return
		default:
		}
		var rfd syscall.FdSet
		rfd.Bits[0] = 1 // stdin is fd 0; set bit 0
		tv := syscall.Timeval{Usec: 100_000}
		n, err := syscall.Select(1, &rfd, nil, nil, &tv)
		if err != nil || n <= 0 {
			continue
		}
		nr, _ := syscall.Read(0, buf)
		if nr > 0 && buf[0] == 0x1b {
			cancel()
			return
		}
	}
}
