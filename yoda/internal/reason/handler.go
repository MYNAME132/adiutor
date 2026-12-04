package reason

import (
	"context"
	"elguja/internal/memory"
	"elguja/internal/rag"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"elguja/internal/httputil"

	openai "github.com/sashabaranov/go-openai"
)

var thinkRe = regexp.MustCompile(`(?s)^<think>(.*?)</think>\s*`)

type Request struct {
	Query     string `json:"query"`
	System    string `json:"system,omitempty"`
	SessionID string `json:"sessionId,omitempty"`
	TurnIndex int    `json:"turnIndex,omitempty"`
}

type Response struct {
	Answer     string  `json:"answer"`
	Thinking   *string `json:"thinking,omitempty"`
	Model      string  `json:"model"`
	DurationMs int64   `json:"durationMs"`
}

type Handler struct {
	Client    *openai.Client
	Model     string
	MemRepo   *memory.Repository
	RagClient *rag.Client
}

func (h *Handler) Handle(w http.ResponseWriter, r *http.Request) {
	var body Request
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httputil.WriteJSON(w, map[string]string{"error": "invalid request body"}, http.StatusBadRequest)
		return
	}

	var messages []openai.ChatCompletionMessage

	systemContent := body.System
	if systemContent == "" {
		systemContent = "You are a helpful assistant."
	}

	if h.MemRepo != nil {
		mems, err := h.MemRepo.FindAll(r.Context())
		if err == nil && len(mems) > 0 {
			systemContent += "\n\n## Memory\n" + buildMemoryBlock(mems)
		}
	}

	messages = append(messages, openai.ChatCompletionMessage{
		Role:    openai.ChatMessageRoleSystem,
		Content: systemContent,
	})

	messages = append(messages, openai.ChatCompletionMessage{
		Role:    openai.ChatMessageRoleUser,
		Content: body.Query,
	})

	start := time.Now()

	completion, err := h.Client.CreateChatCompletion(context.Background(), openai.ChatCompletionRequest{
		Model:    h.Model,
		Messages: messages,
	})
	if err != nil {
		httputil.WriteJSON(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
		return
	}

	durationMs := time.Since(start).Milliseconds()

	content := ""
	if len(completion.Choices) > 0 {
		content = completion.Choices[0].Message.Content
	}

	var thinking *string
	answer := content

	if m := thinkRe.FindStringSubmatch(content); m != nil {
		t := strings.TrimSpace(m[1])
		thinking = &t
		answer = strings.TrimSpace(content[len(m[0]):])
	}

	if h.RagClient != nil && body.SessionID != "" {
		go h.RagClient.Log(rag.LogEntry{
			SessionID:   body.SessionID,
			TurnIndex:   body.TurnIndex,
			Model:       h.Model,
			UserMessage: body.Query,
			Response:    answer,
		})
	}

	httputil.WriteJSON(w, Response{
		Answer:     answer,
		Thinking:   thinking,
		Model:      h.Model,
		DurationMs: durationMs,
	}, http.StatusOK)
}

func buildMemoryBlock(mems []memory.Entry) string {
	lines := make([]string, 0, len(mems))
	for _, m := range mems {
		lines = append(lines, fmt.Sprintf("- %s (%s)", m.Content, m.Type))
	}
	return strings.Join(lines, "\n")
}
