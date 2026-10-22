package main

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/config"
	"github.com/spf13/cobra"
)

const supervisorTokenVariable = "AXERNEL_SUPERVISOR_TOKEN"

func newServeCommand(start func(context.Context, config.SupervisorConfig) error) *cobra.Command {
	var cfg config.SupervisorConfig
	command := &cobra.Command{
		Use:           "serve",
		Short:         "Start the supervisor HTTP server and workers",
		Args:          cobra.NoArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(command *cobra.Command, _ []string) error {
			if err := validateConfig(cfg); err != nil {
				return err
			}
			cfg.APIToken = os.Getenv(supervisorTokenVariable)
			if cfg.APIToken == "" {
				return fmt.Errorf("%s is required", supervisorTokenVariable)
			}

			cfg.Runner.BaseEnvironment = map[string]string{
				"PATH": os.Getenv("PATH"), "HOME": cfg.Runner.WorkingDirectory,
			}
			return start(command.Context(), cfg)
		},
	}
	flags := command.Flags()
	flags.StringVar(&cfg.ListenAddress, "listen-address", "127.0.0.1:8080", "HTTP listen address")
	flags.StringVar(&cfg.DatabasePath, "database-path", "", "SQLite database file (absolute path)")
	flags.StringVar(
		&cfg.CheckpointDirectory,
		"checkpoint-directory",
		"/axernel/state/checkpoints",
		"Checkpoint storage directory (absolute path)",
	)
	flags.IntVar(&cfg.MaxConcurrentReconciles, "max-concurrent-reconciles", 1, "Concurrent reconciles per worker")
	flags.StringVar(&cfg.Runner.RunnerExecutable, "runner-executable", "", "Runner executable (absolute path)")
	flags.StringVar(&cfg.Runner.SessionDirectory, "session-directory", "", "Session storage directory (absolute path)")
	flags.StringVar(&cfg.Runner.WorkingDirectory, "working-directory", "", "Task workspace (absolute path)")
	flags.StringVar(&cfg.Runner.ArtifactDirectory, "artifact-directory", "", "Artifact directory (absolute path)")
	flags.StringVar(&cfg.Runner.SupervisorURL, "supervisor-url", "", "HTTP URL used by the runner to reach the supervisor")
	for _, name := range []string{
		"database-path", "runner-executable", "session-directory",
		"working-directory", "artifact-directory", "supervisor-url",
	} {
		_ = command.MarkFlagRequired(name)
	}
	return command
}

func validateConfig(cfg config.SupervisorConfig) error {
	for _, setting := range []struct{ name, value string }{
		{"database-path", cfg.DatabasePath},
		{"checkpoint-directory", cfg.CheckpointDirectory},
		{"runner-executable", cfg.Runner.RunnerExecutable},
		{"session-directory", cfg.Runner.SessionDirectory},
		{"working-directory", cfg.Runner.WorkingDirectory},
		{"artifact-directory", cfg.Runner.ArtifactDirectory},
	} {
		if !filepath.IsAbs(setting.value) {
			return fmt.Errorf("--%s must be an absolute path", setting.name)
		}
	}
	if cfg.ListenAddress == "" {
		return fmt.Errorf("--listen-address is required")
	}
	if cfg.MaxConcurrentReconciles < 1 {
		return fmt.Errorf("--max-concurrent-reconciles must be positive")
	}
	_, err := url.Parse(cfg.Runner.SupervisorURL)
	if err != nil {
		return fmt.Errorf("--supervisor-url is not a valid URL: %v", err)
	}
	return nil
}
