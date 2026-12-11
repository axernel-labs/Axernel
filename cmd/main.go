package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/axernel-labs/axernel/cmd/clientcmd"
	"github.com/axernel-labs/axernel/cmd/migratecmd"
	"github.com/axernel-labs/axernel/cmd/organisationcmd"
	"github.com/axernel-labs/axernel/cmd/server"
	"github.com/axernel-labs/axernel/pkg/logger"
	"github.com/spf13/cobra"
)

func main() {
	time.Local = time.UTC
	log := logger.NewLogger()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	root := &cobra.Command{
		Use:           "axernel",
		Short:         "Manage Axernel",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	organisation := organisationcmd.NewOrganisationCommand()
	organisation.AddCommand(clientcmd.NewCurrentOrganisationCommand())

	root.AddCommand(
		migratecmd.NewMigrateCommand(),
		organisation,
		clientcmd.NewProjectCommand(),
		clientcmd.NewAgentCommand(),
		clientcmd.NewLoginCommand(),
		server.NewServeCommand(),
	)
	root.AddCommand(clientcmd.NewCatalogCommands()...)

	err := root.ExecuteContext(ctx)
	stop()
	if err != nil {
		log.Error(ctx, "axernel stopped: %v", err)
		os.Exit(1)
	}
}
