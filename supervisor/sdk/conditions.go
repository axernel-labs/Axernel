package sdk

import supervisor "github.com/axernel-labs/axernel/apis/supervisor"

func ConditionTrue(run *supervisor.Run, conditionType supervisor.RunConditionType) bool {
	condition := Condition(run, conditionType)
	return condition != nil &&
		condition.Status == supervisor.TRUE &&
		condition.ObservedRunAttempt == run.Status.RunAttempt
}

func Condition(run *supervisor.Run, conditionType supervisor.RunConditionType) *supervisor.RunCondition {
	for i := range run.Status.Conditions {
		if run.Status.Conditions[i].Type == conditionType {
			return &run.Status.Conditions[i]
		}
	}
	return nil
}
