package skillgroup

import "context"

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) FindAll(ctx context.Context) ([]SkillGroup, error) {
	return s.repo.FindAll(ctx)
}

func (s *Service) Insert(ctx context.Context, name, description string) (SkillGroup, error) {
	return s.repo.Insert(ctx, name, description)
}

func (s *Service) Remove(ctx context.Context, id string) error {
	return s.repo.Remove(ctx, id)
}
