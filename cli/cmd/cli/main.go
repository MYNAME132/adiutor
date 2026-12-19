
package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"strconv"

	"github.com/google/uuid"

	"ai-cli/internal/agent"
	"ai-cli/internal/config"
	"ai-cli/internal/mcp"
	"ai-cli/internal/rag"
	"ai-cli/internal/session"
	"ai-cli/internal/tools"
	"ai-cli/internal/ui"
)

func main() {
	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
		ui.PrintError(fmt.Sprintf("config: %v", err))
		os.Exit(1)
	}

	if cfg.RagAddr == "" {
		ui.PrintError("RAG_ADDR must be set (e.g. localhost:3100)")
		os.Exit(1)
	}

	ragHost, ragPort, err := parseAddr(cfg.RagAddr)
	if err != nil {
		ui.PrintError(fmt.Sprintf("invalid RAG_ADDR %q: %v", cfg.RagAddr, err))
		os.Exit(1)
	}

	toolRegistry := tools.NewRegistry()
	toolRegistry.Register(tools.NewBashTool())
	toolRegistry.Register(tools.NewReadFileTool(cfg.TrustedFolders, cfg.ToolResultMaxChars))
	toolRegistry.Register(tools.NewWriteFileTool(cfg.TrustedFolders))
	toolRegistry.Register(tools.NewListDirTool(cfg.TrustedFolders))

	mcpSvc := mcp.NewService(toolRegistry)
	mcpSvc.LoadAll(ctx, cfg)

	agentSvc := agent.NewService(ragHost, ragPort, toolRegistry, uuid.New().String())

	cmdRegistry := session.NewRegistry()
	cmdRegistry.Register(session.NewHelpCommand(cmdRegistry))
	cmdRegistry.Register(session.NewModelCommand(ragHost, ragPort))
	cmdRegistry.Register(session.NewClearCommand(agentSvc))
	cmdRegistry.Register(session.NewHistoryCommand(agentSvc))
	cmdRegistry.Register(session.NewFileCommand(agentSvc))
	cmdRegistry.Register(session.NewRememberCommand(ragHost, ragPort))
	cmdRegistry.Register(session.NewMemoriesCommand(ragHost, ragPort))
	cmdRegistry.Register(session.NewForgetCommand(ragHost, ragPort))
	cmdRegistry.Register(session.NewToolsCommand(toolRegistry))
	cmdRegistry.Register(session.NewStatusCommand(ragHost, ragPort, toolRegistry))

	memCount := 0
	memResp, err := rag.Call[[]rag.MemoryEntry](ragHost, ragPort, map[string]any{"op": "list"})
	if err == nil && memResp.OK && memResp.Data != nil {
		memCount = len(*memResp.Data)
	}
	ui.PrintWelcome("", memCount)

	ui.NewRepl(cmdRegistry, agentSvc).Start(ctx)
}

func parseAddr(addr string) (host string, port int, err error) {
	h, p, splitErr := net.SplitHostPort(addr)
	if splitErr != nil {
		return "", 0, splitErr
	}
	portNum, convErr := strconv.Atoi(p)
	if convErr != nil {
		return "", 0, fmt.Errorf("port is not a number: %s", p)
	}
	return h, portNum, nil
}
