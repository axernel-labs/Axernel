package axernel

import (
	"context"
	"errors"
	"iter"
	"maps"
	"slices"
	"strings"
	"time"

	api "github.com/axernel-labs/axernel/apis/backend"
)

type SessionState string

const (
	SessionIdle           SessionState = "idle"
	SessionRunning        SessionState = "running"
	SessionRequiresAction SessionState = "requires_action"
	SessionClosed         SessionState = "closed"
)

type Session struct {
	ID                        string
	Name                      string
	State                     SessionState
	AgentID                   string
	AgentVersionID            string
	LatestRunID               string
	Metadata                  map[string]string
	ComputeProviderID         string
	ComputeIdleTimeoutMinutes *int
	CheckpointEnabled         bool
	CreatedAt                 time.Time
	ClosedAt                  *time.Time

	Runs *Runs

	sessions *Sessions
}

type SessionParams struct {
	// AgentID uses the agent's current version. Set AgentVersionID instead to pin one.
	AgentID        string
	AgentVersionID string

	Name           string
	Metadata       map[string]string
	Secrets        map[string]string
	MCPCredentials []MCPCredentials
	Attachments    []Attachment

	// ComputeProvider is the name of one the organisation added. ComputeProviderID is used when it is empty.
	// With neither, the session uses the default.
	ComputeProvider   string
	ComputeProviderID string
	// ComputeIdleTimeoutMinutes uses the compute provider's setting when nil. Zero keeps an idle sandbox running.
	ComputeIdleTimeoutMinutes *int
	// DisableCheckpoints means a session that has run cannot continue once its sandbox is gone.
	DisableCheckpoints bool
}

// SessionFilter returns the sessions that match every field that is set.
type SessionFilter struct {
	AgentID      string
	States       []SessionState
	Metadata     map[string]string
	NameContains string
	NewestFirst  bool
}

type MCPCredentials struct {
	ConnectionName  string
	AuthorizationID string
	Headers         map[string]string
}

type Sessions struct {
	project *Project
}

func (s *Sessions) Create(ctx context.Context, params SessionParams) (*Session, error) {
	agentVersionID, err := s.agentVersionID(ctx, params)
	if err != nil {
		return nil, err
	}

	computeProviderID, err := s.computeProviderID(ctx, params)
	if err != nil {
		return nil, err
	}

	request := api.CreateSessionRequest{
		AgentVersionId:    agentVersionID,
		Name:              optional(params.Name),
		ComputeProviderId: optional(computeProviderID),
		McpCredentials:    mcpCredentials(params.MCPCredentials),
		Attachments:       attachmentInputs(params.Attachments),
	}
	if params.Metadata != nil {
		request.Metadata = &params.Metadata
	}
	if params.Secrets != nil {
		request.Secrets = &params.Secrets
	}
	if params.ComputeIdleTimeoutMinutes != nil {
		request.SetComputeIdleTimeoutMinutes(int32(*params.ComputeIdleTimeoutMinutes))
	}
	if params.DisableCheckpoints {
		request.SetCheckpointEnabled(false)
	}

	session, response, err := s.project.api.SessionsApi.CreateSession(ctx, s.project.ID).CreateSessionRequest(request).Execute()
	if err != nil {
		return nil, responseError(response, err)
	}
	return s.newSession(session), nil
}

func (s *Sessions) Get(ctx context.Context, sessionID string) (*Session, error) {
	session, response, err := s.project.api.SessionsApi.GetSession(ctx, s.project.ID, sessionID).Execute()
	if err != nil {
		return nil, responseError(response, err)
	}
	return s.newSession(session), nil
}

func (s *Sessions) List(ctx context.Context, filter SessionFilter) iter.Seq2[*Session, error] {
	request := s.project.api.SessionsApi.ListSessions(ctx, s.project.ID)
	if filter.AgentID != "" {
		request = request.AgentId(filter.AgentID)
	}
	if len(filter.States) > 0 {
		request = request.State(sessionStates(filter.States))
	}
	if len(filter.Metadata) > 0 {
		request = request.MetadataSelector(metadataSelector(filter.Metadata))
	}
	if filter.NameContains != "" {
		request = request.Search(filter.NameContains)
	}
	if filter.NewestFirst {
		request = request.Sort(api.SESSION_SORT_NEWEST)
	}
	return listAll(request, s.newSession)
}

// Close deletes the sandbox and stops further runs. Past runs and their files stay readable.
func (s *Session) Close(ctx context.Context) (*Session, error) {
	session, response, err := s.sessions.project.api.SessionsApi.CloseSession(ctx, s.sessions.project.ID, s.ID).Execute()
	if err != nil {
		return nil, responseError(response, err)
	}
	return s.sessions.newSession(session), nil
}

func (s *Sessions) agentVersionID(ctx context.Context, params SessionParams) (string, error) {
	hasAgentID := params.AgentID != ""
	hasVersionID := params.AgentVersionID != ""
	if hasAgentID == hasVersionID {
		return "", errors.New("set either AgentID or AgentVersionID")
	}
	if hasVersionID {
		return params.AgentVersionID, nil
	}

	agent, err := s.project.Agents.Get(ctx, params.AgentID)
	if err != nil {
		return "", err
	}
	return agent.CurrentVersion.ID, nil
}

func (s *Sessions) computeProviderID(ctx context.Context, params SessionParams) (string, error) {
	if params.ComputeProvider == "" {
		return params.ComputeProviderID, nil
	}

	provider, err := s.project.organisation.ComputeProviders.Find(ctx, params.ComputeProvider)
	if err != nil {
		return "", err
	}
	return provider.ID, nil
}

func (s *Sessions) newSession(session *api.Session) *Session {
	result := &Session{
		ID:                session.Id,
		Name:              session.Name,
		State:             SessionState(session.State),
		AgentID:           session.AgentId,
		AgentVersionID:    session.AgentVersionId,
		LatestRunID:       session.GetLatestRunId(),
		Metadata:          session.Metadata,
		ComputeProviderID: session.ComputeProviderId,
		CheckpointEnabled: session.CheckpointEnabled,
		CreatedAt:         session.CreatedAt,
		ClosedAt:          session.ClosedAt,
		Runs:              &Runs{api: s.project.api, projectID: s.project.ID, sessionID: session.Id},
		sessions:          s,
	}
	if minutes, ok := session.GetComputeIdleTimeoutMinutesOk(); ok {
		timeout := int(*minutes)
		result.ComputeIdleTimeoutMinutes = &timeout
	}
	return result
}

func sessionStates(states []SessionState) []api.SessionState {
	result := make([]api.SessionState, 0, len(states))
	for _, state := range states {
		result = append(result, api.SessionState(state))
	}
	return result
}

func metadataSelector(metadata map[string]string) string {
	filters := make([]string, 0, len(metadata))
	for _, key := range slices.Sorted(maps.Keys(metadata)) {
		filters = append(filters, key+"="+metadata[key])
	}
	return strings.Join(filters, ",")
}

func mcpCredentials(credentials []MCPCredentials) []api.MCPCredentialsInput {
	inputs := make([]api.MCPCredentialsInput, 0, len(credentials))
	for _, credential := range credentials {
		input := api.MCPCredentialsInput{
			ConnectionName:  credential.ConnectionName,
			AuthorizationId: optional(credential.AuthorizationID),
		}
		if credential.Headers != nil {
			input.Headers = &credential.Headers
		}
		inputs = append(inputs, input)
	}
	return inputs
}

func optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
