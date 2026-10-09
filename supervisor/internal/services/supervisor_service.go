package services

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores"
)

type SupervisorService interface {
	Health(ctx context.Context) error
	ActiveRunID(ctx context.Context) (string, error)
}

type supervisorService struct {
	runs stores.RunStore
}

func NewSupervisorService(runs stores.RunStore) SupervisorService {
	return &supervisorService{runs: runs}
}

func (s *supervisorService) ActiveRunID(ctx context.Context) (string, error) {
	ids, err := s.runs.ListUnfinishedRunIDs(ctx)
	if err != nil {
		return "", err
	}
	if len(ids) == 0 {
		return "", nil
	}
	// The backend assigns one run at a time.
	return ids[0], nil
}

func (s *supervisorService) Health(ctx context.Context) error {
	return s.runs.Ping(ctx)
}
