package memory

import (
	"context"
	"fmt"
	"os"
	"strings"

	"rag/internal/provider"
)

const extractPrompt = `Based on this conversation, list any new coding patterns, preferences, or facts you learned about the user. Format: one item per line, starting with either "pattern:", "preference:", or "fact:". If nothing notable, reply with "none".`

func Extract(ctx context.Context, p provider.ModelProvider, userMsg, assistantMsg string, svc *Service, sessionID string) error {
	if len(userMsg) < 20 {
		return nil
	}

	prompt := fmt.Sprintf("User said: %q\nAssistant replied: %q\n\n%s",
		userMsg, truncate(assistantMsg, 500), extractPrompt)

	msgs := []provider.Message{{Role: provider.RoleUser, Content: prompt}}

	var extraction string
	_, err := p.Chat(ctx, msgs, nil, func(chunk string) {
		extraction += chunk
	})
	if err != nil {
		return err
	}

	normalized := strings.ToLower(strings.TrimSpace(extraction))
	hasContent := strings.Contains(normalized, "pattern:") ||
		strings.Contains(normalized, "preference:") ||
		strings.Contains(normalized, "fact:")

	fmt.Fprintf(os.Stderr, "[memory] extraction: %s\n", truncate(strings.TrimSpace(extraction), 120))

	if !hasContent {
		return nil
	}

	for _, line := range strings.Split(extraction, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "pattern:") {
			_, _ = svc.Insert(ctx, TypePattern, strings.TrimSpace(trimmed[8:]), []string{}, sessionID, "")
		} else if strings.HasPrefix(trimmed, "preference:") {
			_, _ = svc.Insert(ctx, TypePreference, strings.TrimSpace(trimmed[11:]), []string{}, sessionID, "")
		} else if strings.HasPrefix(trimmed, "fact:") {
			_, _ = svc.Insert(ctx, TypeFact, strings.TrimSpace(trimmed[5:]), []string{}, sessionID, "")
		}
	}
	return nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
