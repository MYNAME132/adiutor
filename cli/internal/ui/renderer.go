package ui

import (
	"fmt"
	"os"
	"strings"

	"github.com/fatih/color"
)

var (
	styleTitle      = color.New(color.Bold, color.FgCyan)
	styleResponse   = color.New(color.FgHiWhite)
	styleToolCall   = color.New(color.FgYellow, color.Bold)
	styleToolResult = color.New(color.FgHiBlack)
	stylePrompt     = color.New(color.FgGreen, color.Bold)
	styleMeta       = color.New(color.FgHiBlack)
)

func PrintWelcome(model string, memoryCount int) {
	plural := "ies"
	if memoryCount == 1 {
		plural = "y"
	}
	modelStr := styleMeta.Sprintf(" · %s", model)
	memStr := styleMeta.Sprintf("  %d memor%s loaded · type /help for commands", memoryCount, plural)
	fmt.Println(styleTitle.Sprint("  Ilia's Assistant") + modelStr)
	fmt.Println(memStr)
	fmt.Println()
}

func PrintPrompt() {
	fmt.Fprint(os.Stdout, stylePrompt.Sprint("> "))
}

func PrintChunk(text string) {
	styleResponse.Fprint(os.Stdout, text)
}

func PrintDone() {
	fmt.Fprintln(os.Stdout)
}

func PrintError(msg string) {
	fmt.Println(color.RedString("\nError: %s", msg))
}

func PrintInterrupted() {
	fmt.Fprintln(os.Stdout, color.YellowString("\nInterrupted."))
}

func PrintToolCall(id, name string, args map[string]any) {
	argStr := extractArgDisplay(args)
	fmt.Fprintf(os.Stdout, "\n%s\n", styleToolCall.Sprintf("▸ [%s] %s", name, argStr))
}

func PrintToolResult(id, name, content string) {
	trimmed := strings.TrimRight(content, "\n")
	if trimmed == "" {
		return
	}
	for _, line := range strings.Split(trimmed, "\n") {
		fmt.Fprintln(os.Stdout, styleToolResult.Sprintf("  %s", line))
	}
	fmt.Fprintln(os.Stdout)
}

// extractArgDisplay picks the most meaningful string from a tool's arguments
// for compact single-line display.
func extractArgDisplay(args map[string]any) string {
	for _, key := range []string{"command", "path", "query", "content"} {
		if v, ok := args[key]; ok {
			if s, ok := v.(string); ok {
				return s
			}
		}
	}
	for _, v := range args {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}
