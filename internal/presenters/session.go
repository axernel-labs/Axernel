package presenters

import (
	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/services"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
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
