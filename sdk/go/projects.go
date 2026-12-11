package axernel

import (
	"context"
	"iter"
	"net/url"

	api "github.com/axernel-labs/axernel/apis/backend"
)

// DefaultProjectName is the name of the project created with every new organisation.
const DefaultProjectName = "Default"

type Project struct {
	ID string
	// Name is empty when the project comes from Client.Project.
	Name string

	Agents       *Agents
	Sessions     *Sessions
	Environments *Environments
	Files        *Files

	api          *api.APIClient
	organisation *Organisation
}

// Project makes no request, so it does not report a project that does not exist.
func (c *Client) Project(projectID string) *Project {
	return newProject(c.Organisation, projectID, "")
}

type Projects struct {
	organisation *Organisation
}

// List returns the projects the API token can use.
func (p *Projects) List(ctx context.Context) iter.Seq2[*Project, error] {
	return listInOrganisation(ctx, p.organisation, p.organisation.api.ProjectsApi.ListProjects,
		func(project *api.Project) *Project {
			return newProject(p.organisation, project.Id, project.Name)
		})
}

func (p *Projects) Find(ctx context.Context, name string) (*Project, error) {
	return findByName(p.List(ctx), "project", name, func(project *Project) (string, string) {
		return project.ID, project.Name
	})
}

// Default returns the project created with the organisation. It fails if that project was renamed.
func (p *Projects) Default(ctx context.Context) (*Project, error) {
	return p.Find(ctx, DefaultProjectName)
}

func newProject(organisation *Organisation, id, name string) *Project {
	project := &Project{
		ID:           id,
		Name:         name,
		api:          organisation.api,
		organisation: organisation,
	}
	project.Agents = &Agents{project: project}
	project.Sessions = &Sessions{project: project}
	project.Environments = &Environments{project: project}
	project.Files = &Files{api: project.api, path: project.filesPath}
	return project
}

func (p *Project) filesPath(context.Context) (string, error) {
	return "/api/v1/projects/" + url.PathEscape(p.ID) + "/files", nil
}
