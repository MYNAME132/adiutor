package judge

import (
	"context"
	"elguja/internal/httputil"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"

	openai "github.com/sashabaranov/go-openai"
)

const systemPrompt = `You are a strict response evaluator. Given a prompt and a response, score it across the requested criteria. Reply with a JSON object only — no text outside the JSON. Schema:
{
  "score": <0-10 float, overall>,
  "dimensions": [{ "name": string, "score": <0-10 float>, "rationale": string }],
  "verdict": "pass" | "fail" | "borderline",
  "rationale": string
}
Verdict rules: score >= 7 → "pass", score < 4 → "fail", otherwise "borderline".`

var (
	thinkRe = regexp.MustCompile(`(?s)^<think>.*?</think>\s*`)
	fenceRe = regexp.MustCompile("(?s)```(?:json)?\\s*(.*?)```")
)

type Request struct {
	Prompt    string   `json:"prompt"`
	Response  string   `json:"response"`
	Reference string   `json:"reference,omitempty"`
	Criteria  []string `json:"criteria,omitempty"`
}

type Dimension struct {
	Name      string  `json:"name"`
	Score     float64 `json:"score"`
	Rationale string  `json:"rationale"`
}

type Response struct {
	Score      float64     `json:"score"`
	Dimensions []Dimension `json:"dimensions"`
	Verdict    string      `json:"verdict"`
	Rationale  string      `json:"rationale"`
	Model      string      `json:"model"`
}

type Handler struct {
	Client *openai.Client
	Model  string
}

func (h *Handler) Handle(w http.ResponseWriter, r *http.Request) {
	var body Request
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httputil.WriteJSON(w, map[string]string{"error": "invalid request body"}, http.StatusBadRequest)
		return
	}

	criteria := "accuracy, relevance, completeness, clarity"
	if len(body.Criteria) > 0 {
		criteria = strings.Join(body.Criteria, ", ")
	}

	parts := []string{
		"Prompt: " + body.Prompt,
		"Response: " + body.Response,
	}
	if body.Reference != "" {
		parts = append(parts, "Reference answer: "+body.Reference)
	}
	parts = append(parts, "Criteria: "+criteria)

	completion, err := h.Client.CreateChatCompletion(context.Background(), openai.ChatCompletionRequest{
		Model: h.Model,
		Messages: []openai.ChatCompletionMessage{
			{Role: openai.ChatMessageRoleSystem, Content: systemPrompt},
			{Role: openai.ChatMessageRoleUser, Content: strings.Join(parts, "\n\n")},
		},
	})
	if err != nil {
		httputil.WriteJSON(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
		return
	}

	raw := ""
	if len(completion.Choices) > 0 {
		raw = completion.Choices[0].Message.Content
	}

	stripped := strings.TrimSpace(thinkRe.ReplaceAllString(raw, ""))
	jsonStr := stripped
	if m := fenceRe.FindStringSubmatch(stripped); m != nil {
		jsonStr = strings.TrimSpace(m[1])
	}

	var parsed struct {
		Score      float64     `json:"score"`
		Dimensions []Dimension `json:"dimensions"`
		Verdict    string      `json:"verdict"`
		Rationale  string      `json:"rationale"`
	}

	if err := json.Unmarshal([]byte(jsonStr), &parsed); err != nil {
		httputil.WriteJSON(w, Response{
			Score:      0,
			Dimensions: []Dimension{},
			Verdict:    "borderline",
			Rationale:  raw,
			Model:      h.Model,
		}, http.StatusOK)
		return
	}

	verdict := "borderline"
	if parsed.Verdict == "pass" || parsed.Verdict == "fail" || parsed.Verdict == "borderline" {
		verdict = parsed.Verdict
	}

	dimensions := parsed.Dimensions
	if dimensions == nil {
		dimensions = []Dimension{}
	}

	rationale := parsed.Rationale
	if rationale == "" {
		rationale = raw
	}

	httputil.WriteJSON(w, Response{
		Score:      parsed.Score,
		Dimensions: dimensions,
		Verdict:    verdict,
		Rationale:  rationale,
		Model:      h.Model,
	}, http.StatusOK)
}
