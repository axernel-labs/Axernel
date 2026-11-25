package organisationcmd

import (
	"context"
	"errors"
	"fmt"

	"github.com/Stackdome/Axernel-Strands/cmd/environment"
	"github.com/Stackdome/Axernel-Strands/internal/services"
	"github.com/Stackdome/Axernel-Strands/internal/stores/pgstore"
	modelusagepolicyvalidator "github.com/Stackdome/Axernel-Strands/internal/validator/modelusagepolicy"
	"github.com/Stackdome/Axernel-Strands/pkg/worker"
	"github.com/spf13/cobra"
)

type serverWorkerEnqueuer struct{}

func (serverWorkerEnqueuer) EnqueueAfterCommit(context.Context, worker.Operand) error {
	return nil
}

func newSetModelUsagePolicyCommand() *cobra.Command {
	var organisationID string
	var params services.SetModelUsagePolicyParams
	command := &cobra.Command{
		Use:   "set-model-usage-policy",
		Short: "Create or change an organisation's model spending limit",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.LoadEnv()
			if err != nil {
				return err
			}
			return runSetModelUsagePolicy(cmd, env, organisationID, params)
		},
	}

	flags := command.Flags()
	flags.StringVar(&organisationID, "org", "", "organisation ID")
	flags.Float64Var(&params.MaxLimitUSD, "max-limit-usd", 0, "spending limit in USD")
	flags.StringVar(&params.ResetDuration, "reset-duration", "", "spending window, for example 30d or 1M")
	for _, required := range []string{"org", "max-limit-usd", "reset-duration"} {
		_ = command.MarkFlagRequired(required)
	}
	return command
}

func runSetModelUsagePolicy(
	cmd *cobra.Command, env environment.EnvImpl, organisationID string, params services.SetModelUsagePolicyParams,
) (err error) {
	ctx := cmd.Context()
	defer func() {
		err = errors.Join(err, env.Shutdown(ctx))
	}()

	appEnv := env.Environment()
	if err := appEnv.Config.LoadEnvVariables(); err != nil {
		return err
	}
	if err := env.InitDatabase(ctx); err != nil {
		return err
	}

	policies := services.NewModelUsagePolicyService(services.ModelUsagePolicyServiceSpec{
		GatewayEnabled: appEnv.Config.GatewayEnabled,
		PoliciesStore: pgstore.NewModelUsagePolicyStore(pgstore.ModelUsagePolicyStoreSpec{
			SessionFactory: appEnv.DBSession,
		}),
		Validator:      modelusagepolicyvalidator.NewModelUsagePolicyValidator(),
		AtomicExecutor: pgstore.NewAtomicExecutor(pgstore.AtomicExecutorSpec{SessionFactory: appEnv.DBSession}),
		Enqueuer:       serverWorkerEnqueuer{},
	})
	policy, err := policies.InternalSetForOrganisation(ctx, organisationID, params)
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(cmd.OutOrStdout(), "model usage policy %s\nlimit %.2f USD every %s\ngeneration %d\n",
		policy.ID, policy.MaxLimitUSD, policy.ResetDuration, policy.Generation)
	return err
}
