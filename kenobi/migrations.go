package main

import "embed"

// migrationsFS embeds the raw SQL migration files. They live at the repo root
// (same filenames the Bun service tracked), so the embed directive must sit in
// a root-level file.
//
//go:embed migrations/*.sql
var migrationsFS embed.FS
