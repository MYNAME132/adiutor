package search

import "rag/internal/memory"

// SearchResult is a memory entry plus its cosine-similarity score. The embedded
// MemoryEntry flattens into the same top-level JSON keys the Bun service used,
// with "score" alongside them.
type SearchResult struct {
	memory.MemoryEntry
	Score float64 `json:"score"`
}
