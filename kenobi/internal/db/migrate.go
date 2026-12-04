package db

import (
	"context"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Migrate applies any unapplied .sql files from the embedded migrations
// directory, tracking them by filename in schema_migrations. Each migration
// runs in its own transaction. Behaviour mirrors the original db/migrate.ts.
func Migrate(ctx context.Context, pool *pgxpool.Pool, fsys fs.FS) error {
	_, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			name       TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)
	`)
	if err != nil {
		return err
	}

	entries, err := fs.ReadDir(fsys, "migrations")
	if err != nil {
		return err
	}

	files := make([]string, 0, len(entries))
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".sql") {
			files = append(files, entry.Name())
		}
	}
	sort.Strings(files)

	applied, err := loadApplied(ctx, pool)
	if err != nil {
		return err
	}

	for _, file := range files {
		if applied[file] {
			continue
		}

		content, readErr := fs.ReadFile(fsys, "migrations/"+file)
		if readErr != nil {
			return readErr
		}

		if runErr := runMigration(ctx, pool, file, string(content)); runErr != nil {
			return runErr
		}
		fmt.Printf("  migration applied: %s\n", file)
	}

	return nil
}

func loadApplied(ctx context.Context, pool *pgxpool.Pool) (map[string]bool, error) {
	rows, err := pool.Query(ctx, `SELECT name FROM schema_migrations`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	applied := make(map[string]bool)
	for rows.Next() {
		var name string
		if scanErr := rows.Scan(&name); scanErr != nil {
			return nil, scanErr
		}
		applied[name] = true
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return applied, nil
}

func runMigration(ctx context.Context, pool *pgxpool.Pool, file, sql string) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, execErr := tx.Exec(ctx, sql); execErr != nil {
		return fmt.Errorf("migration %s failed: %w", file, execErr)
	}
	if _, insertErr := tx.Exec(ctx, `INSERT INTO schema_migrations (name) VALUES ($1)`, file); insertErr != nil {
		return fmt.Errorf("migration %s failed: %w", file, insertErr)
	}
	if commitErr := tx.Commit(ctx); commitErr != nil {
		return fmt.Errorf("migration %s failed: %w", file, commitErr)
	}
	return nil
}
