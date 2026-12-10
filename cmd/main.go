package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Stackdome/Axernel-Strands/cmd/clientcmd"
	"github.com/Stackdome/Axernel-Strands/cmd/migratecmd"
	"github.com/Stackdome/Axernel-Strands/cmd/organisationcmd"
	"github.com/Stackdome/Axernel-Strands/cmd/server"
	"github.com/Stackdome/Axernel-Strands/pkg/logger"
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
