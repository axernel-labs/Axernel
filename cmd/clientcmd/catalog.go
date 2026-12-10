package clientcmd

import (
	"context"
	"errors"
	"strconv"
	"strings"

	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/cmd/internal/output"
	sdk "github.com/Stackdome/Axernel-Strands/sdk/go"
	"github.com/spf13/cobra"
)

func NewCatalogCommands() []*cobra.Command {
	return []*cobra.Command{
		newCatalogCommand("model", "Discover configured models", listConfiguredModels),
		newCatalogCommand("model-provider", "Discover model providers", listModelProviders),
		newCatalogCommand("environment", "Discover environments", listEnvironments),
	}
}

func newCatalogCommand(
	name string,
	description string,
	run func(*cobra.Command, *sdk.Client, string) error,
) *cobra.Command {
	command := &cobra.Command{Use: name, Short: description}
	var projectID string
	list := &cobra.Command{
		Use:   "list",
		Short: description,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			id := strings.TrimSpace(projectID)
			if id == "" {
				return errors.New("set --project to a project ID from axernel project list")
			}
			client, err := clientForCommand()
			if err != nil {
				return err
			}
			return run(cmd, client, id)
		},
	}
	list.Flags().StringVar(&projectID, "project", "", "project ID")
	_ = list.MarkFlagRequired("project")
	command.AddCommand(list)
	return command
}

func listConfiguredModels(cmd *cobra.Command, client *sdk.Client, projectID string) error {
	models, err := configuredModelsForProject(cmd.Context(), client, projectID)
	if err != nil {
		return err
	}

	rows := make([][]string, 0, len(models))
	for _, model := range models {
		rows = append(rows, []string{model.Name, string(model.Owner), model.ModelId, model.Id, model.ProviderId})
	}
	headers := []string{"NAME", "OWNER", "UPSTREAM MODEL", "CONFIGURED MODEL ID", "PROVIDER ID"}
	return output.WriteTable(cmd.OutOrStdout(), headers, rows)
}

func listModelProviders(cmd *cobra.Command, client *sdk.Client, projectID string) error {
	ctx := cmd.Context()
	orgID, err := organisationIDForProject(ctx, client, projectID)
	if err != nil {
		return err
	}
	providers, err := listAllPages(client.API.ModelProvidersApi.ListModelProviders(ctx, orgID))
	if err != nil {
		return apiError("list model providers", err)
	}

	rows := make([][]string, 0, len(providers))
	for _, provider := range providers {
		rows = append(rows, []string{provider.Name, string(provider.Owner), provider.Id})
	}
	return output.WriteTable(cmd.OutOrStdout(), []string{"NAME", "OWNER", "PROVIDER ID"}, rows)
}

func listEnvironments(cmd *cobra.Command, client *sdk.Client, projectID string) error {
	environments, err := environmentsForProject(cmd.Context(), client, projectID)
	if err != nil {
		return err
	}

	rows := make([][]string, 0, len(environments))
	for _, environment := range environments {
		version := environment.CurrentVersion
		rows = append(rows, []string{environment.Name, string(environment.Owner), strconv.Itoa(int(version.Version)), version.Id})
	}
	return output.WriteTable(cmd.OutOrStdout(), []string{"NAME", "OWNER", "VERSION", "VERSION ID"}, rows)
}

func configuredModelsForProject(ctx context.Context, client *sdk.Client, projectID string) ([]api.ConfiguredModel, error) {
	orgID, err := organisationIDForProject(ctx, client, projectID)
	if err != nil {
		return nil, err
	}
	models, err := listAllPages(client.API.ConfiguredModelsApi.ListConfiguredModels(ctx, orgID))
	if err != nil {
		return nil, apiError("list configured models", err)
	}
	return models, nil
}

func environmentsForProject(ctx context.Context, client *sdk.Client, projectID string) ([]api.Environment, error) {
	environments, err := listAllPages(client.API.EnvironmentsApi.ListEnvironments(ctx, projectID))
	if err != nil {
		return nil, apiError("list environments", err)
	}
	return environments, nil
}

func organisationIDForProject(ctx context.Context, client *sdk.Client, projectID string) (string, error) {
	project, _, err := client.API.ProjectsApi.GetProject(ctx, projectID).Execute()
	if err != nil {
		return "", apiError("get project", err)
	}
	return project.OrgId, nil
}
