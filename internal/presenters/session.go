package presenters

import (
	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/models"
)

func PresentSession(session models.Session) api.Session {
	return api.Session{
		Id:                        session.ID,
		ProjectId:                 session.ProjectID,
		AgentVersionId:            session.AgentVersionID,
		ComputeProviderId:         session.ComputeProviderID,
		CheckpointEnabled:         session.CheckpointEnabled,
		Name:                      session.Name,
		ComputeIdleTimeoutMinutes: session.ComputeIdleTimeoutMinutes,
		CreatedAt:                 session.CreatedAt,
		UpdatedAt:                 session.UpdatedAt,
	}
}
