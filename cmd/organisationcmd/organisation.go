package organisationcmd

import (
	"errors"
	"fmt"
	"text/tabwriter"

	"github.com/Stackdome/Axernel-Strands/cmd/environment"
	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/services"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/internal/stores/pgstore"
	"github.com/spf13/cobra"
)

func NewOrganisationCommand() *cobra.Command {
	command := &cobra.Command{
		Use:   "organisation",
		Short: "Manage organisations",
	}
	command.AddCommand(newCreateCommand(), newListCommand(), newSetModelUsagePolicyCommand())
	return command
}

func newCreateCommand() *cobra.Command {
	var input services.CreateOrganisationWithAdminInput
	command := &cobra.Command{
		Use:   "create",
		Short: "Create an organisation with its admin user and first project",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.LoadEnv()
			if err != nil {
				return err
			}
			return runCreate(cmd, env, input)
		},
	}

	flags := command.Flags()
	flags.StringVar(&input.OrganisationName, "name", "", "organisation name")
	flags.StringVar(&input.AdminName, "admin-name", "", "admin user's name")
	flags.StringVar(&input.AdminEmail, "admin-email", "", "admin user's email address")
	flags.StringVar(&input.ProjectName, "project", services.DefaultProjectName, "first project name")
	for _, required := range []string{"name", "admin-name", "admin-email"} {
		_ = command.MarkFlagRequired(required)
	}
	return command
}

func runCreate(
	cmd *cobra.Command, env environment.EnvImpl, input services.CreateOrganisationWithAdminInput,
) (err error) {
	ctx := cmd.Context()
	defer func() {
		err = errors.Join(err, env.Shutdown(ctx))
	}()

	if err := env.InitPolicies(ctx); err != nil {
		return err
	}
	password := auth.GeneratePassword()
	input.AdminPassword = &password
	onboarded, err := newOrganisationOnboarding(env.Environment()).CreateOrganisationWithAdmin(ctx, input)
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(cmd.OutOrStdout(), "organisation %s\nadmin user %s\nadmin password %s\nproject %s\n",
		onboarded.Organisation.ID, onboarded.Admin.ID, password, onboarded.Project.ID)
	return err
}

func newListCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all organisations",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := environment.LoadEnv()
			if err != nil {
				return err
			}
			return runList(cmd, env)
		},
	}
}

func runList(cmd *cobra.Command, env environment.EnvImpl) (err error) {
	ctx := cmd.Context()
	defer func() {
		err = errors.Join(err, env.Shutdown(ctx))
	}()

	if err := env.InitPolicies(ctx); err != nil {
		return err
	}
	organisations := newOrganisationService(env.Environment())

	output := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
	if _, err := fmt.Fprintln(output, "ID\tNAME"); err != nil {
		return err
	}
	for page := 1; ; page++ {
		result, err := organisations.InternalList(ctx, stores.ListParams{Page: page, PageSize: stores.MaxPageSize})
		if err != nil {
			return err
		}
		for _, organisation := range result.Items {
			if _, err := fmt.Fprintf(output, "%s\t%s\n", organisation.ID, organisation.Name); err != nil {
				return err
			}
		}
		if page >= result.TotalPages {
			break
		}
	}
	return output.Flush()
}

func newOrganisationService(env *environment.Env) services.OrganisationService {
	return services.NewOrganisationService(services.OrganisationServiceSpec{
		Organisations: pgstore.NewOrganisationStore(pgstore.OrganisationStoreSpec{SessionFactory: env.DBSession}),
		OrganisationMemberships: pgstore.NewOrganisationMembershipStore(pgstore.OrganisationMembershipStoreSpec{
			SessionFactory: env.DBSession,
		}),
		PermissionService: auth.NewPermissionService(auth.PermissionServiceSpec{
			Policies: env.PolicyManager,
			OrganisationResolver: pgstore.NewOrganisationResolver(pgstore.OrganisationResolverSpec{
				SessionFactory: env.DBSession,
			}),
		}),
	})
}

func newOrganisationOnboarding(env *environment.Env) services.OrganisationOnboarding {
	atomicExecutor := pgstore.NewAtomicExecutor(pgstore.AtomicExecutorSpec{SessionFactory: env.DBSession})
	memberships := services.NewMembershipWriter(services.MembershipWriterSpec{
		Organisations: pgstore.NewOrganisationStore(pgstore.OrganisationStoreSpec{SessionFactory: env.DBSession}),
		OrganisationMemberships: pgstore.NewOrganisationMembershipStore(pgstore.OrganisationMembershipStoreSpec{
			SessionFactory: env.DBSession,
		}),
		ProjectMemberships: pgstore.NewProjectMembershipStore(pgstore.ProjectMembershipStoreSpec{
			SessionFactory: env.DBSession,
		}),
		APITokens:      pgstore.NewAPITokenStore(pgstore.APITokenStoreSpec{SessionFactory: env.DBSession}),
		RoleBindings:   env.PolicyManager,
		AtomicExecutor: atomicExecutor,
		Logger:         env.Logger,
	})
	return services.NewOrganisationOnboarding(services.OrganisationOnboardingSpec{
		Users:          pgstore.NewUserStore(pgstore.UserStoreSpec{SessionFactory: env.DBSession}),
		Organisations:  pgstore.NewOrganisationStore(pgstore.OrganisationStoreSpec{SessionFactory: env.DBSession}),
		Projects:       pgstore.NewProjectStore(pgstore.ProjectStoreSpec{SessionFactory: env.DBSession}),
		Memberships:    memberships,
		AtomicExecutor: atomicExecutor,
	})
}
