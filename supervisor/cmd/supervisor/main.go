package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/Stackdome/Axernel-Strands/pkg/logger"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/checkpoints"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/config"
	"github.com/spf13/cobra"
)

func main() {
	log := logger.NewLogger()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	root := &cobra.Command{
		Use:           "supervisor",
		Short:         "Manage agent runner execution",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.AddCommand(newServeCommand(func(ctx context.Context, cfg config.SupervisorConfig) error {
		return run(ctx, cfg, log)
	}))

	root.AddCommand(newRestoreCommand(checkpoints.NewFilesystemRestorer()))
	root.AddCommand(newRestoreStatusCommand())

	err := root.ExecuteContext(ctx)
	stop()
	if err != nil {
		log.Error(ctx, "supervisor stopped: %v", err)
		os.Exit(1)
	}
}
