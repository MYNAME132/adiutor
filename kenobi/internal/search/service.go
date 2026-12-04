package search

import (
	"context"

	"rag/internal/embedder"
)

// Service embeds the incoming query (using the "search_query: " task prefix)
// and hands the resulting vector literal to the repository.
type Service struct {
	repo     *Repository
	embedder *embedder.Service
}

func NewService(repo *Repository, emb *embedder.Service) *Service {
	return &Service{repo: repo, embedder: emb}
}

func (s *Service) Search(ctx context.Context, query string, topK int, threshold float64) ([]SearchResult, error) {
	vec, err := s.embedder.Embed(query, "search_query: ")
	if err != nil {
		return nil, err
	}
	return s.repo.SemanticSearch(ctx, embedder.VectorLiteral(vec), topK, threshold)
}
