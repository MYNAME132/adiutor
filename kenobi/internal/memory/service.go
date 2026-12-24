package memory

import (
	"context"

	"rag/internal/embedder"
)

// Service holds the business logic for memories: it generates the embedding for
// new content (using the "search_document: " task prefix) before delegating the
// write to the repository.
type Service struct {
	repo     *Repository
	embedder *embedder.Service
}

func NewService(repo *Repository, emb *embedder.Service) *Service {
	return &Service{repo: repo, embedder: emb}
}

func (s *Service) FindAll(ctx context.Context) ([]MemoryEntry, error) {
	return s.repo.FindAll(ctx)
}

func (s *Service) Insert(ctx context.Context, memType MemoryType, content string, tags []string, sessionID string, skillGroup string) (MemoryEntry, error) {
	vec, err := s.embedder.Embed(content, "search_document: ")
	if err != nil {
		return MemoryEntry{}, err
	}
	return s.repo.Insert(ctx, memType, content, tags, sessionID, skillGroup, embedder.VectorLiteral(vec))
}

func (s *Service) FindBySkillGroups(ctx context.Context, groups []string) ([]MemoryEntry, error) {
	return s.repo.FindBySkillGroups(ctx, groups)
}

func (s *Service) Remove(ctx context.Context, id string) error {
	return s.repo.Remove(ctx, id)
}
