package db

import (
	"context"
	"fmt"
	"os"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
)

// New builds a pgx connection pool from the POSTGRES_* environment variables,
// matching the defaults used by the original Bun service.
func New(ctx context.Context) (*pgxpool.Pool, error) {
	host := getenv("POSTGRES_HOST", "localhost")
	port := getenvInt("POSTGRES_PORT", 5432)
	database := getenv("POSTGRES_DB", "ai_assistant")
	user := getenv("POSTGRES_USER", "ai")
	password := getenv("POSTGRES_PASSWORD", "ai")

	dsn := fmt.Sprintf(
		"host=%s port=%d dbname=%s user=%s password=%s",
		host, port, database, user, password,
	)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}
	return pool, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getenvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}
