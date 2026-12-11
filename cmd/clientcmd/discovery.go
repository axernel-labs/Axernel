package clientcmd

import (
	"context"
	"errors"

	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/cmd/internal/output"
	sdk "github.com/Stackdome/Axernel-Strands/sdk/go"
	"github.com/spf13/cobra"
)

func NewCurrentOrganisationCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "current",
		Short: "Show the current organisation",
		Args:  cobra.NoArgs,
		RunE:  showCurrentOrganisation,
	}
}

func NewProjectCommand() *cobra.Command {
	command := &cobra.Command{Use: "project", Short: "Discover projects"}
	command.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List projects available to the current credential",
		Args:  cobra.NoArgs,
		RunE:  listProjects,
	})
	return command
}

func showCurrentOrganisation(cmd *cobra.Command, _ []string) error {
	client, err := clientForCommand()
	if err != nil {
		return err
	}

	organisation, err := currentOrganisation(cmd.Context(), client)
	if err != nil {
		return err
	}

	return output.WriteTable(cmd.OutOrStdout(), []string{"ID", "NAME"}, [][]string{
		{organisation.Id, organisation.Name},
	})
}

func listProjects(cmd *cobra.Command, _ []string) error {
	client, err := clientForCommand()
	if err != nil {
		return err
	}

	organisation, err := currentOrganisation(cmd.Context(), client)
	if err != nil {
		return err
	}

	projects, err := listAllPages(client.API.ProjectsApi.ListProjects(cmd.Context(), organisation.Id))
	if err != nil {
		return apiError("list projects", err)
	}

	rows := make([][]string, 0, len(projects))
	for _, project := range projects {
		rows = append(rows, []string{project.Id, project.Name})
	}
	return output.WriteTable(cmd.OutOrStdout(), []string{"ID", "NAME"}, rows)
}

func currentOrganisation(ctx context.Context, client *sdk.Client) (api.Organisation, error) {
	result, _, err := client.API.OrganisationsApi.ListCurrentUserOrganisations(ctx).
		PageSize(2).Execute()
	if err != nil {
		return api.Organisation{}, apiError("get current organisation", err)
	}
	if len(result.Items) != 1 {
		return api.Organisation{}, errors.New("the API token must resolve to one current organisation")
	}
	return result.Items[0].Organisation, nil
}
