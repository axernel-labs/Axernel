package server

import (
	"context"
	"errors"

	"github.com/Stackdome/Axernel-Strands/cmd/environment"
	"github.com/spf13/cobra"
)

func NewServeCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "Run the Axernel HTTP API",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.LoadEnv()
			if err != nil {
				return err
			}

			return runServe(cmd.Context(), env)
		},
	}
}

func runServe(ctx context.Context, env environment.EnvImpl) (err error) {
	defer func() {
		err = errors.Join(err, env.Shutdown(ctx))
	}()

	if err := env.Init(ctx); err != nil {
		return err
	}

	server, err := newAPIServer(env.Environment())
	if err != nil {
		return err
	}
	return server.Run(ctx)
}
