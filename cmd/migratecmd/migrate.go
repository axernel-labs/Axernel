package migratecmd

import (
	"context"
	"errors"

	"github.com/Stackdome/Axernel-Strands/cmd/environment"
	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/spf13/cobra"
)

func NewMigrateCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "migrate",
		Short: "Run database migrations",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.LoadEnv()
			if err != nil {
				return err
			}
			return runMigrate(cmd.Context(), env)
		},
	}
}

func runMigrate(ctx context.Context, env environment.EnvImpl) (err error) {
	defer func() {
		err = errors.Join(err, env.Shutdown(ctx))
	}()

	if err := env.InitDatabase(ctx); err != nil {
		return err
	}
	return db.Migrate(env.Environment().DBSession.New(ctx))
}
