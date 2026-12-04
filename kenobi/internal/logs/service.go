package logs

import "context"

// Service is a thin wrapper over the logs repository; logs have no additional
// business logic beyond the write itself.
type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) InsertLog(ctx context.Context, entry LogEntry) (InsertResult, error) {
	return s.repo.InsertLog(ctx, entry)
}
