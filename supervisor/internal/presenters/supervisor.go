package presenters

import api "github.com/axernel-labs/axernel/apis/supervisor"

const (
	supervisorReady = "ready"
	supervisorBusy  = "busy"
)

func PresentSupervisorStatus(activeRunID string) api.SupervisorStatus {
	if activeRunID == "" {
		return api.SupervisorStatus{State: supervisorReady}
	}
	return api.SupervisorStatus{State: supervisorBusy, ActiveRunId: &activeRunID}
}
