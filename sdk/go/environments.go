package axernel

import (
	"context"
	"iter"

	api "github.com/axernel-labs/axernel/apis/backend"
)

type Environment struct {
	ID             string
	Name           string
	Description    string
	CurrentVersion EnvironmentVersion
	// BuiltIn means the environment comes with this Axernel server, not from the project.
	BuiltIn bool
}

type EnvironmentVersion struct {
	ID     string
	Number int
	Image  string
}

type Environments struct {
	project *Project
}

// List returns every environment the project's agents can use.
func (e *Environments) List(ctx context.Context) iter.Seq2[*Environment, error] {
	return listAll(e.project.api.EnvironmentsApi.ListEnvironments(ctx, e.project.ID), newEnvironment)
}

func (e *Environments) Find(ctx context.Context, name string) (*Environment, error) {
	return findByName(e.List(ctx), "environment", name, func(environment *Environment) (string, string) {
		return environment.ID, environment.Name
	})
}

func newEnvironment(environment *api.Environment) *Environment {
	return &Environment{
		ID:          environment.Id,
		Name:        environment.Name,
		Description: environment.Description,
		CurrentVersion: EnvironmentVersion{
			ID:     environment.CurrentVersion.Id,
			Number: int(environment.CurrentVersion.Version),
			Image:  environment.CurrentVersion.Spec.Image,
		},
		BuiltIn: environment.Owner == api.ENVIRONMENT_OWNER_PLATFORM,
	}
}
