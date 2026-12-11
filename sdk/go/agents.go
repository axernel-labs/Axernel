package axernel

import (
	"context"
	"iter"
	"time"

	api "github.com/axernel-labs/axernel/apis/backend"
)

type Agent struct {
	ID             string
	Name           string
	Description    string
	CurrentVersion AgentVersion
	CreatedAt      time.Time
	UpdatedAt      time.Time

	project  *Project
	settings AgentParams
}

type AgentVersion struct {
	ID        string
	Number    int
	CreatedAt time.Time
}

type Agents struct {
	project *Project
}

func (a *Agents) Create(ctx context.Context, params AgentParams) (*Agent, error) {
	params, err := a.project.resolveNames(ctx, params)
	if err != nil {
		return nil, err
	}

	agent, response, err := a.project.api.AgentsApi.CreateAgent(ctx, a.project.ID).
		CreateAgentRequest(params.createRequest()).
		Execute()
	if err != nil {
		return nil, responseError(response, err)
	}
	return a.newAgent(agent), nil
}

func (a *Agents) Get(ctx context.Context, agentID string) (*Agent, error) {
	agent, response, err := a.project.api.AgentsApi.GetAgent(ctx, a.project.ID, agentID).Execute()
	if err != nil {
		return nil, responseError(response, err)
	}
	return a.newAgent(agent), nil
}

func (a *Agents) List(ctx context.Context) iter.Seq2[*Agent, error] {
	return listAll(a.project.api.AgentsApi.ListAgents(ctx, a.project.ID), a.newAgent)
}

func (a *Agents) Find(ctx context.Context, name string) (*Agent, error) {
	return findByName(a.List(ctx), "agent", name, func(agent *Agent) (string, string) {
		return agent.ID, agent.Name
	})
}

// Settings returns a copy of the current version's settings.
func (a *Agent) Settings() AgentParams {
	return a.settings.copy()
}

// Update saves the changes that edit makes to the agent's settings as a new version. Existing sessions keep theirs.
// It fails with the code conflict when someone else has saved the agent since it was read.
func (a *Agent) Update(ctx context.Context, edit func(settings *AgentParams)) (*Agent, error) {
	settings := a.Settings()
	edit(&settings)
	settings, err := a.project.resolveNames(ctx, settings)
	if err != nil {
		return nil, err
	}

	agent, response, err := a.project.api.AgentsApi.UpdateAgent(ctx, a.project.ID, a.ID).
		UpdateAgentRequest(settings.updateRequest(a.CurrentVersion.Number)).
		Execute()
	if err != nil {
		return nil, responseError(response, err)
	}
	return a.project.Agents.newAgent(agent), nil
}

func (a *Agents) newAgent(agent *api.Agent) *Agent {
	return &Agent{
		ID:          agent.Id,
		Name:        agent.Name,
		Description: agent.Description,
		CurrentVersion: AgentVersion{
			ID:        agent.CurrentVersion.Id,
			Number:    int(agent.CurrentVersion.Version),
			CreatedAt: agent.CurrentVersion.CreatedAt,
		},
		CreatedAt: agent.CreatedAt,
		UpdatedAt: agent.UpdatedAt,
		project:   a.project,
		settings:  agentSettings(agent),
	}
}
