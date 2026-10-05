package presenters

import api "github.com/Stackdome/Axernel-Strands/apis/supervisor"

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
