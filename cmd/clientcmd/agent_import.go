package clientcmd

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/cmd/internal/output"
	sdk "github.com/Stackdome/Axernel-Strands/sdk/go"
	"github.com/spf13/cobra"
)

type agentImportOptions struct {
	projectID            string
	filePath             string
	configuredModelID    string
	environmentVersionID string
}

func NewAgentCommand() *cobra.Command {
	command := &cobra.Command{Use: "agent", Short: "Manage agents"}
	var options agentImportOptions
	importCommand := &cobra.Command{
		Use:     "import",
		Short:   "Create an agent from a YAML file",
		Example: "  axernel agent import --project PROJECT_ID --file agent.yaml",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return importAgent(cmd, options)
		},
	}

	flags := importCommand.Flags()
	flags.StringVar(&options.projectID, "project", "", "project ID")
	flags.StringVar(&options.filePath, "file", "", "path to the agent YAML file")
	flags.StringVar(&options.configuredModelID, "configured-model-id", "", "configured model ID to use instead of the YAML name")
	flags.StringVar(&options.environmentVersionID, "environment-version-id", "", "environment version ID to pin")
	_ = importCommand.MarkFlagRequired("project")
	_ = importCommand.MarkFlagRequired("file")

	command.AddCommand(importCommand)
	return command
}

func importAgent(cmd *cobra.Command, options agentImportOptions) error {
	projectID := strings.TrimSpace(options.projectID)
	if projectID == "" {
		return errors.New("set --project to a project ID from axernel project list")
	}
	manifest, err := readAgentManifest(options.filePath)
	if err != nil {
		return err
	}

	modelName := strings.TrimSpace(manifest.Model)
	environmentName := strings.TrimSpace(manifest.Environment)
	modelID := strings.TrimSpace(options.configuredModelID)
	environmentVersionID := strings.TrimSpace(options.environmentVersionID)
	if modelID == "" && modelName == "" {
		return errors.New("set model in the YAML or pass --configured-model-id")
	}
	if environmentVersionID == "" && environmentName == "" {
		return errors.New("set environment in the YAML or pass --environment-version-id")
	}

	client, err := clientForCommand()
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	if modelID == "" {
		modelID, err = configuredModelIDByName(ctx, client, projectID, modelName)
		if err != nil {
			return err
		}
	}
	if environmentVersionID == "" {
		environmentVersionID, err = environmentVersionIDByName(ctx, client, projectID, environmentName)
		if err != nil {
			return err
		}
	}

	request := api.CreateAgentRequest{
		Name:                 manifest.Name,
		Description:          manifest.Description,
		ConfiguredModelId:    modelID,
		EnvironmentVersionId: environmentVersionID,
		Spec:                 *manifest.Spec,
	}
	agent, _, err := client.API.AgentsApi.CreateAgent(ctx, projectID).CreateAgentRequest(request).Execute()
	if err != nil {
		return apiError("create agent", err)
	}
	return output.WriteTable(cmd.OutOrStdout(), []string{"ID", "NAME", "VERSION"}, [][]string{
		{agent.Id, agent.Name, strconv.Itoa(int(agent.CurrentVersion.Version))},
	})
}

func configuredModelIDByName(ctx context.Context, client *sdk.Client, projectID, name string) (string, error) {
	models, err := configuredModelsForProject(ctx, client, projectID)
	if err != nil {
		return "", err
	}
	var ids []string
	for _, model := range models {
		if model.Name == name {
			ids = append(ids, model.Id)
		}
	}
	return selectCatalogID("configured model", name, "--configured-model-id", ids)
}

func environmentVersionIDByName(ctx context.Context, client *sdk.Client, projectID, name string) (string, error) {
	environments, err := environmentsForProject(ctx, client, projectID)
	if err != nil {
		return "", err
	}
	var ids []string
	for _, environment := range environments {
		if environment.Name == name {
			ids = append(ids, environment.CurrentVersion.Id)
		}
	}
	return selectCatalogID("environment", name, "--environment-version-id", ids)
}

func selectCatalogID(resource, name, overrideFlag string, ids []string) (string, error) {
	switch len(ids) {
	case 0:
		return "", fmt.Errorf("no %s named %q", resource, name)
	case 1:
		return ids[0], nil
	default:
		return "", fmt.Errorf("%s %q matches IDs %s. Use %s to choose one",
			resource, name, strings.Join(ids, ", "), overrideFlag)
	}
}
