package presenters_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/presenters"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestPresenters(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Run Presenter")
}

var _ = Describe("deriving a run phase from current-attempt conditions", func() {
	condition := func(kind models.RunConditionType, attempt int, status models.RunConditionStatus) models.RunCondition {
		return models.RunCondition{Type: kind, ObservedRunAttempt: attempt, Status: status}
	}

	DescribeTable("presents the display phase without modifying stored status",
		func(conditions []models.RunCondition, phase string) {
			at := time.Date(2026, 9, 29, 8, 0, 0, 0, time.UTC)
			run := models.Run{
				ID: "run-1",
				Spec: models.RunSpec{
					Agent: models.AgentSpec{OutputSchema: json.RawMessage(`{"type":"object"}`)},
					Input: models.RunInput{Data: json.RawMessage(`{}`)},
				},
				Status: models.RunStatus{
					RunAttempt: 2, Conditions: conditions, StartedAt: &at,
					SubmissionAttempts: 3,
					Failure:            &models.RunFailure{Code: models.RunFailureRunnerProtocol, Message: "invalid event"},
				},
			}
			before, err := json.Marshal(run.Status)
			Expect(err).NotTo(HaveOccurred())
			response, err := presenters.PresentRun(run)
			Expect(err).NotTo(HaveOccurred())
			Expect(response.Status.Phase).To(Equal(phase))
			Expect(response.Status.SubmissionAttempts).To(Equal(int32(3)))
			if phase == "failed" {
				Expect(response.Status.Failure).NotTo(BeNil())
			} else {
				Expect(response.Status.Failure).To(BeNil())
			}
			if !run.Status.IsConditionTrue(models.RunExecutionStartedCondition) {
				Expect(response.Status.StartedAt).To(BeNil())
			}
			after, err := json.Marshal(run.Status)
			Expect(err).NotTo(HaveOccurred())
			Expect(after).To(Equal(before))
		},
		Entry("no observation", nil, "preparing"),
		Entry("started", []models.RunCondition{
			condition(models.RunExecutionStartedCondition, 2, models.RunConditionTrue),
		}, "running"),
		Entry("completed takes precedence over started", []models.RunCondition{
			condition(models.RunExecutionStartedCondition, 2, models.RunConditionTrue),
			condition(models.RunCompletedCondition, 2, models.RunConditionTrue),
		}, "completed"),
		Entry("failed takes precedence over completed", []models.RunCondition{
			condition(models.RunFailedCondition, 2, models.RunConditionTrue),
			condition(models.RunCompletedCondition, 2, models.RunConditionTrue),
		}, "failed"),
		Entry("previous attempt's observations are stale", []models.RunCondition{
			condition(models.RunExecutionStartedCondition, 1, models.RunConditionTrue),
			condition(models.RunFailedCondition, 1, models.RunConditionTrue),
			condition(models.RunCompletedCondition, 1, models.RunConditionTrue),
		}, "preparing"),
		Entry("false and unknown are not established facts", []models.RunCondition{
			condition(models.RunFailedCondition, 2, models.RunConditionFalse),
			condition(models.RunCompletedCondition, 2, models.RunConditionUnknown),
		}, "preparing"),
	)
})
