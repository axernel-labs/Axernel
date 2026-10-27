package services

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/internal/worker/imagepreload"
	"github.com/Stackdome/Axernel-Strands/pkg/worker"
)

type ImagePreloadEnqueuer interface {
	EnqueueAfterCommit(ctx context.Context, operand worker.Operand) error
}

type ImagePreloadService interface {
	Discover(ctx context.Context) ([]string, error)
	ScheduleForEnvironment(ctx context.Context, environmentID string) error
}

type ImagePreloadServiceSpec struct {
	ImagePreloadStore stores.ImagePreloadStore
	Enqueuer          ImagePreloadEnqueuer
}

type imagePreloadService struct {
	preloadsStore stores.ImagePreloadStore
	enqueuer      ImagePreloadEnqueuer
}

func NewImagePreloadService(spec ImagePreloadServiceSpec) ImagePreloadService {
	return &imagePreloadService{
		preloadsStore: spec.ImagePreloadStore,
		enqueuer:      spec.Enqueuer,
	}
}

func (s *imagePreloadService) Discover(ctx context.Context) ([]string, error) {
	targets, err := s.preloadsStore.ListTargets(ctx)
	if err != nil {
		return nil, err
	}

	ids := make([]string, 0, len(targets))
	for _, target := range targets {
		preload, err := s.preloadsStore.Ensure(
			ctx,
			target.ProviderID,
			target.Image,
		)
		if err != nil {
			return nil, err
		}

		ids = append(ids, preload.ID)
	}

	return ids, nil
}

func (s *imagePreloadService) ScheduleForEnvironment(ctx context.Context, environmentID string) error {
	targets, err := s.preloadsStore.ListTargetsForEnvironment(ctx, environmentID)
	if err != nil {
		return err
	}

	for _, target := range targets {
		preload, err := s.preloadsStore.Ensure(ctx, target.ProviderID, target.Image)
		if err != nil {
			return err
		}

		if err := s.enqueuer.EnqueueAfterCommit(ctx, imagepreload.ImagePreloadOperand{ID: preload.ID}); err != nil {
			return err
		}
	}

	return nil
}
