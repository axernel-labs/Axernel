package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/checkpoints"
	"github.com/spf13/cobra"
)

const restoreCompletionMarkerPath = "/axernel/state/supervisor/checkpoint-restored"

type restoreStatus struct {
	Completed bool `json:"completed"`
}

func newRestoreCommand(restorer checkpoints.Restorer) *cobra.Command {
	var checkpointRunID string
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
			completed, err := checkpointRestoreCompleted(checkpointRunID)
			if err != nil {
				return err
			}
			if completed {
				return nil
			}
			if err := restorer.Restore(command.Context(), spec); err != nil {
				return err
			}
			return writeRestoreCompletionMarker(checkpointRunID)
		},
	}

	flags := command.Flags()
	flags.StringVar(&checkpointRunID, "checkpoint-run-id", "", "Run owning the checkpoint")
	flags.StringVar(&spec.CheckpointPath, "checkpoint", "", "Checkpoint archive (absolute path)")
	flags.StringVar(&spec.WorkspaceDirectory, "working-directory", "", "Workspace destination (absolute path)")
	flags.StringVar(&spec.SessionDirectory, "session-directory", "", "Session storage destination (absolute path)")
	for _, name := range []string{"checkpoint-run-id", "checkpoint", "working-directory", "session-directory"} {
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

func newRestoreStatusCommand() *cobra.Command {
	var checkpointRunID string
	command := &cobra.Command{
		Use:   "restore-status",
		Short: "Check whether a checkpoint was restored",
		Args:  cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			completed, err := checkpointRestoreCompleted(checkpointRunID)
			if err != nil {
				return err
			}
			return json.NewEncoder(command.OutOrStdout()).Encode(restoreStatus{Completed: completed})
		},
	}
	command.Flags().StringVar(&checkpointRunID, "checkpoint-run-id", "", "Run owning the checkpoint")
	_ = command.MarkFlagRequired("checkpoint-run-id")
	return command
}

func checkpointRestoreCompleted(checkpointRunID string) (bool, error) {
	if checkpointRunID == "" {
		return false, fmt.Errorf("checkpoint run ID is required")
	}
	content, err := os.ReadFile(restoreCompletionMarkerPath)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return false, nil
	case err != nil:
		return false, fmt.Errorf("read restore completion marker: %w", err)
	case string(content) != checkpointRunID:
		return false, fmt.Errorf("restore completion marker does not match checkpoint %s", checkpointRunID)
	default:
		return true, nil
	}
}

func writeRestoreCompletionMarker(checkpointRunID string) error {
	directory := filepath.Dir(restoreCompletionMarkerPath)
	if err := os.MkdirAll(directory, 0700); err != nil {
		return fmt.Errorf("create restore marker directory: %w", err)
	}
	temporary, err := os.CreateTemp(directory, ".checkpoint-restored-*")
	if err != nil {
		return fmt.Errorf("create restore completion marker: %w", err)
	}
	defer func() { _ = os.Remove(temporary.Name()) }()
	_, writeErr := temporary.WriteString(checkpointRunID)
	if err := errors.Join(writeErr, temporary.Close()); err != nil {
		return fmt.Errorf("write restore completion marker: %w", err)
	}
	if err := os.Rename(temporary.Name(), restoreCompletionMarkerPath); err != nil {
		return fmt.Errorf("publish restore completion marker: %w", err)
	}
	return nil
}
