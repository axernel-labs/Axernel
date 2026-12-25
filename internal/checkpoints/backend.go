package checkpoints

import (
	"context"

	supervisor "github.com/axernel-labs/axernel/apis/supervisor"
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/pkg/compute"
)

type PublishInput struct {
	Run     *models.Run
	Session *models.Session
}

type CaptureInput struct {
	Run           *models.Run
	Session       *models.Session
	Instance      *models.ComputeInstance
	SupervisorRun *supervisor.Run
}

type RestorePlan struct {
	StartupMode   models.ComputeInstanceStartupMode
	RestoreConfig *compute.RestoreConfig
}

type Backend interface {
	Capture(ctx context.Context, input CaptureInput) (data *models.CheckpointData, captured bool, err error)
	GetRestorePlan(checkpoint *models.RunCheckpoint) (*RestorePlan, error)
	Restore(ctx context.Context, instance *models.ComputeInstance, checkpoint *models.RunCheckpoint) error
	Delete(ctx context.Context, checkpoint *models.RunCheckpoint) error
}
