package main

import (
	"context"
	"elguja/internal/db"
	"elguja/internal/health"
	"elguja/internal/judge"
	"elguja/internal/memory"
	"elguja/internal/rag"
	"elguja/internal/reason"
	"log"
	"net/http"
	"os"

	openai "github.com/sashabaranov/go-openai"
)

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	ctx := context.Background()

	engineHost := getEnv("YODA_ENGINE_HOST", "http://localhost:8000")
	apiKey := getEnv("YODA_ENGINE_API_KEY", "colibri")
	model := getEnv("YODA_MODEL", "deepseek-v4-flash")
	port := getEnv("PORT", "3200")

	cfg := openai.DefaultConfig(apiKey)
	cfg.BaseURL = engineHost + "/v1"
	client := openai.NewClientWithConfig(cfg)

	pool, err := db.New(ctx)
	if err != nil {
		log.Printf("warn: postgres unavailable, memory context disabled: %v", err)
		pool = nil
	}

	var memRepo *memory.Repository
	if pool != nil {
		memRepo = memory.NewRepository(pool)
	}

	var ragClient *rag.Client
	if ragHost := getEnv("RAG_HOST", ""); ragHost != "" {
		ragPort := getEnv("RAG_PORT", "3100")
		ragClient = rag.NewClient(ragHost, ragPort)
	}

	healthHandler := &health.Handler{EngineHost: engineHost}
	judgeHandler := &judge.Handler{Client: client, Model: model}
	reasonHandler := &reason.Handler{
		Client:    client,
		Model:     model,
		MemRepo:   memRepo,
		RagClient: ragClient,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler.Handle)
	mux.HandleFunc("POST /judge", judgeHandler.Handle)
	mux.HandleFunc("POST /reason", reasonHandler.Handle)

	log.Printf("elguja service ready on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
