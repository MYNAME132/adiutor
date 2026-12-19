package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"

	"rag/internal/agent"
	"rag/internal/db"
	"rag/internal/embedder"
	"rag/internal/logs"
	"rag/internal/memory"
	"rag/internal/provider"
	"rag/internal/search"
	"rag/internal/server"
)

func main() {
	// Bun auto-loads .env; Go does not, so load it best-effort.
	if err := godotenv.Load(); err != nil {
		log.Printf("no .env file loaded: %v", err)
	}

	ctx := context.Background()

	pool, err := db.New(ctx)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()

	if err := db.Migrate(ctx, pool, migrationsFS); err != nil {
		log.Fatalf("migration failed: %v", err)
	}

	emb := embedder.NewService()

	memoryRepo := memory.NewRepository(pool)
	memoryService := memory.NewService(memoryRepo, emb)

	searchRepo := search.NewRepository(pool)
	searchService := search.NewService(searchRepo, emb)

	logsRepo := logs.NewRepository(pool)
	logsService := logs.NewService(logsRepo)

	var p provider.ModelProvider
	ollamaHost := os.Getenv("OLLAMA_HOST")
	model := os.Getenv("MODEL")
	if ollamaHost != "" && model != "" {
		numCtx := 8192
		if v := os.Getenv("OLLAMA_NUM_CTX"); v != "" {
			if n, err := strconv.Atoi(v); err == nil && n > 0 {
				numCtx = n
			}
		}
		prov, err := provider.NewOllamaProvider(ollamaHost, model, numCtx)
		if err != nil {
			log.Printf("warning: could not init Ollama provider: %v", err)
		} else {
			p = prov
			fmt.Printf("[provider] model loaded: %s (num_ctx=%d)\n", model, numCtx)
		}
	} else {
		log.Printf("warning: OLLAMA_HOST or MODEL not set — chat and extract ops will be unavailable")
	}

	agentSvc := agent.NewService(p, searchService)

	dispatcher := server.NewDispatcher(memoryService, searchService, logsService, pool, p, agentSvc)

	port := 3100
	if v := os.Getenv("PORT"); v != "" {
		if pv, parseErr := strconv.Atoi(v); parseErr == nil {
			port = pv
		}
	}

	srv := server.New(dispatcher)
	if err := srv.Listen(port); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
