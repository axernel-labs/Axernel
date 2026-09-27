package strandsrequest_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/strandsrequest"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestStrandsRequest(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Strands Request")
}

var _ = Describe("building a Strands runner request", func() {
	var run models.Run
	var runtime strandsrequest.Runtime
	var credentials map[string]string

	BeforeEach(func() {
		run = models.Run{
			ID: "run-1",
			Spec: models.RunSpec{
				Input: models.RunInput{Data: json.RawMessage(`{"task":"write a note"}`)},
				Agent: models.AgentSpec{
					Instructions: "Complete the task.",
					OutputSchema: json.RawMessage(`{"type":"object","properties":{"summary":{"type":"string"}},"required":["summary"]}`),
				},
				Model: models.ModelSpec{
					BaseURL: "https://model.example/v1", ModelID: "example-model",
					CredentialRef: "model-key", ContextWindowLimit: 200000,
				},
				Limits: models.RunLimits{MaxSteps: 20},
			},
			Status: models.RunStatus{Phase: models.RunPreparing},
		}
		runtime = strandsrequest.Runtime{
			SessionDirectory: "/axernel/sessions", WorkingDirectory: "/workspace",
			ArtifactDirectory: "/workspace/artifacts", RuntimeExecutable: "/axernel/agent-runtime",
			SupervisorURL: "http://127.0.0.1:8080", BaseEnvironment: map[string]string{"PATH": "/usr/bin:/bin"},
		}
		credentials = map[string]string{"model-key": "test-secret"}
	})

	It("puts the model key only in the child environment", func() {
		prepared, err := strandsrequest.Build(run, credentials, runtime)
		Expect(err).NotTo(HaveOccurred())

		Expect(prepared.Environment).To(Equal([]string{
			"AXERNEL_MODEL_API_KEY=test-secret", "PATH=/usr/bin:/bin",
		}))
		Expect(string(prepared.Request)).To(HaveSuffix("\n"))
		Expect(string(prepared.Request)).NotTo(ContainSubstring("test-secret"))
		Expect(prepared.Request).To(MatchJSON(`{
			"protocolVersion":2,
			"runId":"run-1",
			"sessionDirectory":"/axernel/sessions",
			"workingDirectory":"/workspace",
			"secretEnvironmentVariables":[],
			"configuration":{
				"instructions":"Complete the task.",
				"outputSchema":{"type":"object","properties":{"summary":{"type":"string"}},"required":["summary"]},
				"mcpServers":{}
			},
			"submission":{
				"runtimeExecutable":"/axernel/agent-runtime",
				"supervisorUrl":"http://127.0.0.1:8080"
			},
			"artifacts":{"directory":"/workspace/artifacts","requirements":[]},
			"input":{"data":{"task":"write a note"}},
			"model":{
				"baseUrl":"https://model.example/v1",
				"modelId":"example-model",
				"apiKeyEnvironmentVariable":"AXERNEL_MODEL_API_KEY",
				"contextWindowLimit":200000
			},
			"limits":{"maxSteps":20}
		}`))
	})

	It("uses the run credential if the baseline has the same variable name", func() {
		runtime.BaseEnvironment["AXERNEL_MODEL_API_KEY"] = "baseline-value"
		prepared, err := strandsrequest.Build(run, credentials, runtime)
		Expect(err).NotTo(HaveOccurred())
		Expect(prepared.Environment).To(Equal([]string{
			"AXERNEL_MODEL_API_KEY=test-secret", "PATH=/usr/bin:/bin",
		}))
		Expect(runtime.BaseEnvironment["AXERNEL_MODEL_API_KEY"]).To(Equal("baseline-value"))
	})

	It("sends a reply as a new prompt in an existing session", func() {
		sessionID := "session-1"
		run.Spec.SessionID = &sessionID
		run.Spec.Input = models.RunInput{Reply: &models.Reply{
			ToRunID: "earlier-run",
			Answers: []models.ReplyAnswer{{QuestionID: "question-1", Value: "Use repository A"}},
		}}

		prepared, err := strandsrequest.Build(run, credentials, runtime)
		Expect(err).NotTo(HaveOccurred())
		var value struct {
			SessionID         string          `json:"sessionId"`
			ResumeInterrupted bool            `json:"resumeInterrupted"`
			Input             json.RawMessage `json:"input"`
		}
		Expect(json.Unmarshal(prepared.Request, &value)).To(Succeed())
		Expect(value.SessionID).To(Equal(sessionID))
		Expect(value.ResumeInterrupted).To(BeFalse())
		Expect(value.Input).To(MatchJSON(`{
			"reply":{"toRunId":"earlier-run","answers":[{"questionId":"question-1","value":"Use repository A"}]}
		}`))
	})

	It("leaves an already-started run to the recovery path", func() {
		run.Status.Phase = models.RunRunning
		_, err := strandsrequest.Build(run, credentials, runtime)
		Expect(errors.Is(err, strandsrequest.ErrRecoveryRequired)).To(BeTrue())
	})

	It("leaves a run with a generated session ID to the recovery path", func() {
		sessionID := "session-1"
		run.Status.SessionID = &sessionID
		_, err := strandsrequest.Build(run, credentials, runtime)
		Expect(errors.Is(err, strandsrequest.ErrRecoveryRequired)).To(BeTrue())
	})

	It("rejects capabilities that are not mapped yet", func() {
		run.Spec.MCPServers = map[string]models.MCPServer{"github": {}}
		_, err := strandsrequest.Build(run, credentials, runtime)
		Expect(errors.Is(err, strandsrequest.ErrCapabilityNotMapped)).To(BeTrue())
	})

	It("requires the model credential", func() {
		_, err := strandsrequest.Build(run, nil, runtime)
		Expect(errors.Is(err, strandsrequest.ErrModelCredentialMissing)).To(BeTrue())
	})
})
