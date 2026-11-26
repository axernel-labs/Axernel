package presenters

import (
	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

func PresentSession(session models.Session) api.Session {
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
		CreatedAt:                 session.CreatedAt,
		UpdatedAt:                 session.UpdatedAt,
	}
}

func PresentSessionList(result *stores.PaginatedResult[models.Session]) api.SessionList {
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
