package checkpoints

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
)

type RunCapturerSpec struct {
	WorkspaceDirectory  string
	SessionDirectory    string
	CheckpointDirectory string
	Capturer            Capturer
}

type runCapturer struct {
	workspaceDirectory  string
	sessionDirectory    string
	checkpointDirectory string
	capturer            Capturer
}

func NewRunCapturer(spec RunCapturerSpec) *runCapturer {
	return &runCapturer{
		workspaceDirectory:  spec.WorkspaceDirectory,
		sessionDirectory:    spec.SessionDirectory,
		checkpointDirectory: spec.CheckpointDirectory,
		capturer:            spec.Capturer,
	}
}

func (c *runCapturer) Capture(ctx context.Context, runID string) (models.RunCheckpoint, error) {
	checkpointPath := filepath.Join(c.checkpointDirectory, runID+".tar.gz")
	err := c.capturer.Capture(ctx, CaptureSpec{
		WorkspaceDirectory: c.workspaceDirectory,
		SessionDirectory:   c.sessionDirectory,
		DestinationPath:    checkpointPath,
	})
	if err != nil {
		return models.RunCheckpoint{}, fmt.Errorf("capture checkpoint for run %s: %w", runID, err)
	}

	info, err := os.Stat(checkpointPath)
	if err != nil {
		return models.RunCheckpoint{}, fmt.Errorf("inspect captured checkpoint for run %s: %w", runID, err)
	}
	return models.RunCheckpoint{Path: checkpointPath, SizeBytes: info.Size()}, nil
}
