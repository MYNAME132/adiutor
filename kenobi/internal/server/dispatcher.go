package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"rag/internal/agent"
	"rag/internal/logs"
	"rag/internal/memory"
	"rag/internal/provider"
	"rag/internal/search"
)

const basePrompt = `You are an expert coding assistant running locally. You can execute shell commands and read/write files to help the user. Be concise — show only relevant code and explain briefly.`

// Dispatcher is the controller layer: it decodes a request, routes it to the
// right service, and writes the response to the connection.
type Dispatcher struct {
	memory   *memory.Service
	search   *search.Service
	logs     *logs.Service
	pool     *pgxpool.Pool
	provider provider.ModelProvider
	agent    *agent.Service
}

func NewDispatcher(
	mem *memory.Service,
	srch *search.Service,
	lg *logs.Service,
	pool *pgxpool.Pool,
	p provider.ModelProvider,
	agentSvc *agent.Service,
) *Dispatcher {
	return &Dispatcher{memory: mem, search: srch, logs: lg, pool: pool, provider: p, agent: agentSvc}
}

type request struct {
	Op        string             `json:"op"`
	Entry     json.RawMessage    `json:"entry"`
	ID        string             `json:"id"`
	Query     string             `json:"query"`
	TopK      *int               `json:"topK"`
	Threshold *float64           `json:"threshold"`
	// chat
	SessionID string             `json:"sessionId"`
	Messages  []provider.Message `json:"messages"`
	Tools     []provider.ToolDef `json:"tools"`
	// extract
	UserMsg      string `json:"userMsg"`
	AssistantMsg string `json:"assistantMsg"`
	// set_model
	Model string `json:"model"`
	// skill-group injection
	Skills []string `json:"skills"`
}

type okResponse struct {
	Ok   bool        `json:"ok"`
	Data interface{} `json:"data"`
}

type errResponse struct {
	Ok    bool   `json:"ok"`
	Error string `json:"error"`
}

type healthData struct {
	Status   string `json:"status"`
	Postgres string `json:"postgres"`
	Embedder string `json:"embedder"`
}

type streamChunk struct {
	Type    string `json:"type"`
	Content string `json:"content,omitempty"`
}

type streamDone struct {
	Type      string             `json:"type"`
	ToolCalls []provider.ToolCall `json:"toolCalls"`
}

func ok(data interface{}) okResponse {
	return okResponse{Ok: true, Data: data}
}

func fail(msg string) errResponse {
	return errResponse{Ok: false, Error: msg}
}

func writeJSON(conn net.Conn, v interface{}) {
	out, err := json.Marshal(v)
	if err != nil {
		out, _ = json.Marshal(fail("internal error"))
	}
	conn.Write(append(out, '\n'))
}

// Dispatch decodes a single request line, routes to the right handler, and
// writes all response lines to conn.
func (d *Dispatcher) Dispatch(ctx context.Context, conn net.Conn, line []byte) {
	var req request
	if err := json.Unmarshal(line, &req); err != nil {
		writeJSON(conn, fail("invalid json"))
		return
	}

	switch req.Op {
	case "list":
		writeJSON(conn, d.list(ctx))
	case "save":
		writeJSON(conn, d.save(ctx, req))
	case "delete":
		writeJSON(conn, d.remove(ctx, req))
	case "search":
		writeJSON(conn, d.searchMemories(ctx, req))
	case "log":
		writeJSON(conn, d.log(ctx, req))
	case "health":
		writeJSON(conn, d.health(ctx))
	case "chat":
		d.chat(ctx, conn, req)
	case "agent":
		d.agentOp(ctx, conn, req)
	case "extract":
		writeJSON(conn, d.extract(ctx, req))
	case "get_model":
		writeJSON(conn, d.getModel())
	case "set_model":
		writeJSON(conn, d.setModel(req))
	default:
		writeJSON(conn, fail(fmt.Sprintf("unknown op: %s", req.Op)))
	}
}

func (d *Dispatcher) list(ctx context.Context) interface{} {
	entries, err := d.memory.FindAll(ctx)
	if err != nil {
		return fail(err.Error())
	}
	return ok(entries)
}

func (d *Dispatcher) save(ctx context.Context, req request) interface{} {
	var entry struct {
		Type       memory.MemoryType `json:"type"`
		Content    string            `json:"content"`
		Tags       []string          `json:"tags"`
		SkillGroup string            `json:"skillGroup"`
	}
	if err := json.Unmarshal(req.Entry, &entry); err != nil {
		return fail(err.Error())
	}
	if entry.Tags == nil {
		entry.Tags = []string{}
	}

	result, err := d.memory.Insert(ctx, entry.Type, entry.Content, entry.Tags, req.SessionID, entry.SkillGroup)
	if err != nil {
		return fail(err.Error())
	}
	return ok(result)
}

func (d *Dispatcher) remove(ctx context.Context, req request) interface{} {
	if err := d.memory.Remove(ctx, req.ID); err != nil {
		return fail(err.Error())
	}
	return ok(nil)
}

func (d *Dispatcher) searchMemories(ctx context.Context, req request) interface{} {
	topK := 5
	if req.TopK != nil {
		topK = *req.TopK
	}
	threshold := 0.6
	if req.Threshold != nil {
		threshold = *req.Threshold
	}

	results, err := d.search.Search(ctx, req.Query, topK, threshold)
	if err != nil {
		return fail(err.Error())
	}
	return ok(results)
}

func (d *Dispatcher) log(ctx context.Context, req request) interface{} {
	var entry logs.LogEntry
	if err := json.Unmarshal(req.Entry, &entry); err != nil {
		return fail(err.Error())
	}

	record, err := d.logs.InsertLog(ctx, entry)
	if err != nil {
		return fail(err.Error())
	}
	return ok(record)
}

func (d *Dispatcher) health(ctx context.Context) interface{} {
	postgres := "ok"
	if err := d.pool.Ping(ctx); err != nil {
		postgres = "error"
	}

	status := "ok"
	if postgres != "ok" {
		status = "degraded"
	}

	return ok(healthData{Status: status, Postgres: postgres, Embedder: "ok"})
}

func (d *Dispatcher) chat(ctx context.Context, conn net.Conn, req request) {
	if d.provider == nil {
		writeJSON(conn, fail("no LLM provider configured (set OLLAMA_HOST and MODEL)"))
		return
	}
	if len(req.Messages) == 0 {
		writeJSON(conn, fail("messages required"))
		return
	}

	// find last user message for memory search
	var lastUserMsg string
	for i := len(req.Messages) - 1; i >= 0; i-- {
		if req.Messages[i].Role == provider.RoleUser {
			lastUserMsg = req.Messages[i].Content
			break
		}
	}

	// tier 1: deterministic skill-group rules
	var skillLines []string
	if len(req.Skills) > 0 {
		entries, err := d.memory.FindBySkillGroups(ctx, req.Skills)
		if err == nil {
			for _, e := range entries {
				skillLines = append(skillLines, "- "+e.Content)
			}
		}
	}

	// tier 2: semantic search over conversation memories (skill_group IS NULL)
	var memLines []string
	if lastUserMsg != "" {
		results, err := d.search.Search(ctx, lastUserMsg, 5, 0.6)
		if err == nil {
			for _, r := range results {
				memLines = append(memLines, fmt.Sprintf("- %s (%s)", r.Content, r.Type))
			}
		}
	}

	systemContent := basePrompt
	if len(skillLines) > 0 {
		systemContent += "\n\n## Rules for this task:\n" + strings.Join(skillLines, "\n")
	}
	if len(memLines) > 0 {
		systemContent += "\n\n## What I know about you:\n" + strings.Join(memLines, "\n")
	}

	msgs := append([]provider.Message{{Role: provider.RoleSystem, Content: systemContent}}, req.Messages...)

	toolCalls, err := d.provider.Chat(ctx, msgs, req.Tools, func(chunk string) {
		out, _ := json.Marshal(streamChunk{Type: "chunk", Content: chunk})
		conn.Write(append(out, '\n'))
	})
	if err != nil {
		writeJSON(conn, fail(err.Error()))
		return
	}

	if toolCalls == nil {
		toolCalls = []provider.ToolCall{}
	}
	out, _ := json.Marshal(streamDone{Type: "done", ToolCalls: toolCalls})
	conn.Write(append(out, '\n'))
}

func (d *Dispatcher) extract(ctx context.Context, req request) interface{} {
	if d.provider == nil {
		return fail("no LLM provider configured (set OLLAMA_HOST and MODEL)")
	}
	go func() {
		if err := memory.Extract(context.Background(), d.provider, req.UserMsg, req.AssistantMsg, d.memory, req.SessionID); err != nil {
			fmt.Fprintf(os.Stderr, "[memory] extract failed: %v\n", err)
		}
	}()
	return ok(nil)
}

func (d *Dispatcher) getModel() interface{} {
	if d.provider == nil {
		return fail("no LLM provider configured")
	}
	return ok(map[string]string{"model": d.provider.Model()})
}

func (d *Dispatcher) setModel(req request) interface{} {
	if d.provider == nil {
		return fail("no LLM provider configured")
	}
	if req.Model == "" {
		return fail("model field required")
	}
	d.provider.SetModel(req.Model, "")
	fmt.Printf("[provider] model switched to %s\n", req.Model)
	return ok(map[string]string{"model": req.Model})
}

func (d *Dispatcher) agentOp(ctx context.Context, conn net.Conn, req request) {
	if d.provider == nil {
		writeJSON(conn, fail("no LLM provider configured (set OLLAMA_HOST and MODEL)"))
		return
	}
	if d.agent == nil {
		writeJSON(conn, fail("agent service not initialized"))
		return
	}
	if len(req.Messages) == 0 {
		writeJSON(conn, fail("messages required"))
		return
	}

	var lastUserMsg string
	for i := len(req.Messages) - 1; i >= 0; i-- {
		if req.Messages[i].Role == provider.RoleUser {
			lastUserMsg = req.Messages[i].Content
			break
		}
	}

	var skillLines []string
	if len(req.Skills) > 0 {
		entries, err := d.memory.FindBySkillGroups(ctx, req.Skills)
		if err == nil {
			for _, e := range entries {
				skillLines = append(skillLines, "- "+e.Content)
			}
		}
	}

	var memLines []string
	if lastUserMsg != "" {
		results, err := d.search.Search(ctx, lastUserMsg, 5, 0.6)
		if err == nil {
			for _, r := range results {
				memLines = append(memLines, fmt.Sprintf("- %s (%s)", r.Content, r.Type))
			}
		}
	}

	systemContent := basePrompt
	if len(skillLines) > 0 {
		systemContent += "\n\n## Rules for this task:\n" + strings.Join(skillLines, "\n")
	}
	if len(memLines) > 0 {
		systemContent += "\n\n## What I know about you:\n" + strings.Join(memLines, "\n")
	}

	d.agent.RunAgent(ctx, conn, req.Messages, systemContent, req.Tools)
}

