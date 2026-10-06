package main

import (
	"fmt"
	"path/filepath"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/checkpoints"
	"github.com/spf13/cobra"
)

func newRestoreCommand(restorer checkpoints.Restorer) *cobra.Command {
	spec := checkpoints.RestoreSpec{
		RunnerUID: runnerUID,
		RunnerGID: runnerGID,
	}

	command := &cobra.Command{
		Use:   "restore",
		Short: "Restore workspace and sessions from a checkpoint",
		Args:  cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			if err := validateRestoreFlags(spec); err != nil {
				return err
			}
			return restorer.Restore(command.Context(), spec)
		},
	}

	flags := command.Flags()
	flags.StringVar(&spec.CheckpointPath, "checkpoint", "", "Checkpoint archive (absolute path)")
	flags.StringVar(&spec.WorkspaceDirectory, "working-directory", "", "Workspace destination (absolute path)")
	flags.StringVar(&spec.SessionDirectory, "session-directory", "", "Session storage destination (absolute path)")
	for _, name := range []string{"checkpoint", "working-directory", "session-directory"} {
		_ = command.MarkFlagRequired(name)
	}
	return command
}

func validateRestoreFlags(spec checkpoints.RestoreSpec) error {
	for _, flag := range []struct{ name, value string }{
		{"checkpoint", spec.CheckpointPath},
		{"working-directory", spec.WorkspaceDirectory},
		{"session-directory", spec.SessionDirectory},
	} {
		if !filepath.IsAbs(flag.value) {
			return fmt.Errorf("--%s must be an absolute path", flag.name)
		}
	}
	return nil
}
