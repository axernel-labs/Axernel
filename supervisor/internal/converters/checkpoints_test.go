package converters_test

import (
	"context"
	"encoding/json"
	"time"

	api "github.com/Stackdome/Axernel-Strands/apis/supervisor"
	contract "github.com/Stackdome/Axernel-Strands/supervisor"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/converters"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/presenters"
	"github.com/getkin/kin-openapi/openapi3"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("checkpoint contract", func() {
	var document *openapi3.T
	BeforeEach(func() {
		var err error
		document, err = openapi3.NewLoader().LoadFromData(contract.OpenAPI)
		Expect(err).NotTo(HaveOccurred())
		Expect(document.Validate(context.Background())).To(Succeed())
	})

	DescribeTable("maps the checkpoint flag through assignment and presentation", func(value *bool, enabled bool) {
		assignment, err := converters.ToRunAssignment(api.AssignRunRequest{Spec: api.RunSpec{
			CheckpointEnabled: value,
			Input:             api.RunInput{DataInput: &api.DataInput{Data: map[string]any{"task": "review"}}},
			Agent:             api.AgentSpec{OutputSchema: map[string]any{"type": "object"}},
		}})
		Expect(err).NotTo(HaveOccurred())
		Expect(assignment.Spec.CheckpointEnabled).To(Equal(enabled))
		response, err := presenters.PresentRun(models.Run{Spec: assignment.Spec})
		Expect(err).NotTo(HaveOccurred())
		Expect(response.Spec.GetCheckpointEnabled()).To(Equal(enabled))
		Expect(response.Status.Checkpoint).To(BeNil())
	}, Entry("omitted defaults to false", nil, false),
		Entry("enabled", api.PtrBool(true), true), Entry("disabled", api.PtrBool(false), false))

	It("presents checkpoint metadata and its readiness condition", func() {
		at := time.Date(2026, 10, 4, 15, 0, 0, 0, time.UTC)
		response, err := presenters.PresentRun(models.Run{
			ID: "run-123",
			Spec: models.RunSpec{
				CheckpointEnabled: true,
				Input:             models.RunInput{Data: json.RawMessage(`{}`)},
				Agent:             models.AgentSpec{OutputSchema: json.RawMessage(`{"type":"object"}`)},
			},
			Status: models.RunStatus{
				RunAttempt: 1,
				Checkpoint: &models.RunCheckpoint{Path: "/axernel/state/checkpoints/run-123.tar.gz", SizeBytes: 48210},
				Conditions: []models.RunCondition{{
					Type: models.RunCheckpointReadyCondition, Status: models.RunConditionTrue,
					ObservedRunAttempt: 1, LastTransitionTime: at,
					Reason: "CheckpointCaptured", Message: "Workspace and session state captured.",
				}},
			},
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(response.Status.Checkpoint).To(Equal(&api.RunCheckpoint{
			Path:      "/axernel/state/checkpoints/run-123.tar.gz",
			SizeBytes: 48210,
		}))
		Expect(response.Status.Conditions).To(HaveLen(1))
		Expect(response.Status.Conditions[0].Type).To(Equal(api.CHECKPOINT_READY))
		encoded, err := json.Marshal(response.Status)
		Expect(err).NotTo(HaveOccurred())
		var value any
		Expect(json.Unmarshal(encoded, &value)).To(Succeed())
		Expect(document.Components.Schemas["RunStatus"].Value.VisitJSON(value)).To(Succeed())
	})

	It("retains authenticated download and removes manual capture", func() {
		endpoint := document.Paths.Find("/internal/v1/runs/{runId}/checkpoint")
		Expect(endpoint).NotTo(BeNil())
		Expect(endpoint.Post).To(BeNil())
		Expect(endpoint.Get).NotTo(BeNil())
		Expect(endpoint.Get.OperationID).To(Equal("getCheckpoint"))
		Expect(endpoint.Get.Security).To(BeNil(), "download inherits global authentication")
		Expect(document.Security).To(ContainElement(openapi3.SecurityRequirement{"SupervisorBearer": []string{}}))
	})
})
