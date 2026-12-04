package db

import (
	"context"
	"fmt"
	"os"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
)

func New(ctx context.Context) (*pgxpool.Pool, error) {
	host := getenv("POSTGRES_HOST", "localhost")
	port := getenvInt("POSTGRES_PORT", 5432)
	database := getenv("POSTGRES_DB", "ai_assistant")
	user := getenv("YODA_DB_USER", "yoda_reader")
	password := getenv("YODA_DB_PASSWORD", "yoda_reader")

	dsn := fmt.Sprintf(
		"host=%s port=%d dbname=%s user=%s password=%s",
		host, port, database, user, password,
	)

	return pgxpool.New(ctx, dsn)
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
