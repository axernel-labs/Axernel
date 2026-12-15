package presenters

import (
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/internal/services"
	"github.com/axernel-labs/axernel/internal/stores"
	"github.com/axernel-labs/axernel/sdk/go/api"
)

func PresentSession(sessionWithActivity services.SessionWithActivity) api.Session {
	session := sessionWithActivity.Session
	activity := sessionWithActivity.Activity
	metadata := session.Metadata
	if metadata == nil {
		metadata = map[string]string{}
	}

	return api.Session{
		Metadata:                  metadata,
		Id:                        session.ID,
		ProjectId:                 session.ProjectID,
		AgentId:                   session.AgentID,
		AgentVersionId:            session.AgentVersionID,
		ComputeProviderId:         session.ComputeProviderID,
		CheckpointEnabled:         session.CheckpointEnabled,
		Name:                      session.Name,
		ComputeIdleTimeoutMinutes: session.ComputeIdleTimeoutMinutes,
		State:                     string(activity.State),
		LatestRunId:               activity.LatestRunID,
		RequiredActions:           presentSessionRequiredActions(activity.RequiredActions),
		Attachments:               presentAttachments(session.Attachments),
		McpDefaults:               presentSessionMCPDefaults(sessionWithActivity.MCPDefaults),
		ClosedAt:                  session.ClosedAt,
		CreatedAt:                 session.CreatedAt,
		UpdatedAt:                 session.UpdatedAt,
	}
}

func PresentSessionList(result *stores.PaginatedResult[services.SessionWithActivity]) api.SessionList {
	items := make([]api.Session, 0, len(result.Items))
	for _, session := range result.Items {
		items = append(items, PresentSession(session))
	}

	return api.SessionList{
		Items:      items,
		Total:      result.Total,
		Page:       int32(result.Page),
		PageSize:   int32(result.PageSize),
		TotalPages: int32(result.TotalPages),
	}
}

func presentSessionMCPDefaults(defaults []models.SessionMCPCredentials) []api.SessionMCPDefault {
	if defaults == nil {
		return nil
	}

	presented := make([]api.SessionMCPDefault, 0, len(defaults))
	for _, credential := range defaults {
		presented = append(presented, api.SessionMCPDefault{
			ConnectionId:    credential.ConnectionID,
			AuthorizationId: credential.AuthorizationID,
		})
	}
	return presented
}

func presentSessionRequiredActions(actions []services.SessionRequiredAction) []api.SessionRequiredAction {
	presented := make([]api.SessionRequiredAction, 0, len(actions))
	for _, action := range actions {
		if action.InputRequest != nil {
			presented = append(presented, api.SessionRequiredAction{
				Type: string(api.SESSION_REQUIRED_ACTION_TYPE_INPUT_REQUEST),
				InputRequest: &api.SessionInputRequest{
					RunId:     action.InputRequest.RunID,
					Questions: presentRunQuestions(action.InputRequest.Questions),
				},
			})
		}
	}
	return presented
}
