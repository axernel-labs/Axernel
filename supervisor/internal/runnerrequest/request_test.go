package runnerrequest_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/axernel-labs/axernel/supervisor/internal/config"
	"github.com/axernel-labs/axernel/supervisor/internal/models"
	"github.com/axernel-labs/axernel/supervisor/internal/runnerrequest"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestRunnerRequest(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Runner Request")
}

var _ = Describe("building a runner request", func() {
	var run models.Run
	var runnerConfig config.RunnerConfig
	var credentials map[string]string

	BeforeEach(func() {
		run = models.Run{
			ID: "run-1",
			Spec: models.RunSpec{
				Input: models.RunInput{Data: json.RawMessage(`{"task":"write a note"}`)},
				Agent: models.AgentSpec{
					Instructions: "Complete the task.",
					OutputSchema: json.RawMessage(
						`{"type":"object","properties":{"summary":{"type":"string"}},"required":["summary"]}`,
					),
				},
				Model: models.ModelSpec{
					BaseURL: "https://model.example/v1", ModelID: "example-model",
					CredentialRef: "model-key", ContextWindowLimit: 200000,
				},
				Limits: models.RunLimits{MaxSteps: 20},
			},
			Status: models.RunStatus{RunAttempt: 2},
		}
		runnerConfig = config.RunnerConfig{
			SessionDirectory: "/axernel/sessions", WorkingDirectory: "/workspace",
			ArtifactDirectory: "/workspace/artifacts",
			SupervisorURL:     "http://127.0.0.1:8080", BaseEnvironment: map[string]string{"PATH": "/usr/bin:/bin"},
		}
		credentials = map[string]string{"model-key": "test-secret"}
	})

	It("forwards the dynamic artifact policy", func() {
		maximum := int32(5)
		run.Spec.DynamicArtifacts = &models.DynamicArtifactPolicy{
			MinFiles: 1,
			MaxFiles: &maximum,
		}

		prepared, err := runnerrequest.Build(runnerrequest.BuildSpec{
			Run: run, Credentials: credentials, RunnerConfig: runnerConfig,
		})
		Expect(err).NotTo(HaveOccurred())

		var request struct {
			Artifacts struct {
				Dynamic json.RawMessage
			}
		}
		Expect(json.Unmarshal(prepared.Request, &request)).To(Succeed())
		Expect(request.Artifacts.Dynamic).To(MatchJSON(`{
            "minFiles": 1,
            "maxFiles": 5
        }`))
	})

	DescribeTable("forwards built-in tool permissions",
		func(tools []string, expected string) {
			run.Spec.Agent.BuiltinTools = tools

			prepared, err := runnerrequest.Build(runnerrequest.BuildSpec{
				Run: run, Credentials: credentials, RunnerConfig: runnerConfig,
			})
			Expect(err).NotTo(HaveOccurred())

			var request struct {
				Configuration struct {
					BuiltinTools json.RawMessage
				}
			}
			Expect(json.Unmarshal(prepared.Request, &request)).To(Succeed())
			Expect(string(request.Configuration.BuiltinTools)).To(Equal(expected))
		},
		Entry("runner defaults", []string(nil), ""),
		Entry("all disabled", []string{}, "[]"),
		Entry("read only", []string{"read"}, `["read"]`),
	)

	It("forwards the absolute deadline and configured reasoning effort", func() {
		run.Spec.Limits.DeadlineAt = time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
		runnerConfig.ReasoningEffort = "low"
		prepared, err := runnerrequest.Build(runnerrequest.BuildSpec{
			Run: run, Credentials: credentials, RunnerConfig: runnerConfig,
		})
		Expect(err).NotTo(HaveOccurred())
		var request struct {
			Model  struct{ ReasoningEffort string }
			Limits struct{ DeadlineAt time.Time }
		}
		Expect(json.Unmarshal(prepared.Request, &request)).To(Succeed())
		Expect(request.Model.ReasoningEffort).To(Equal("low"))
		Expect(request.Limits.DeadlineAt).To(Equal(run.Spec.Limits.DeadlineAt))
	})

	DescribeTable(
		"constructs the submission endpoint for the run attempt",
		func(baseURL, runID string, attempt int, expected string) {
			runnerConfig.SupervisorURL = baseURL
			run.ID = runID
			run.Status.RunAttempt = attempt
			prepared, err := runnerrequest.Build(runnerrequest.BuildSpec{
				Run: run, Credentials: credentials, RunnerConfig: runnerConfig,
				Session: runnerrequest.Session{ID: run.Spec.SessionID},
			})
			Expect(err).NotTo(HaveOccurred())
			var request struct {
				Submission struct {
					URL string `json:"url"`
				} `json:"submission"`
			}
			Expect(json.Unmarshal(prepared.Request, &request)).To(Succeed())
			Expect(request.Submission.URL).To(Equal(expected))
		},
		Entry(
			"trailing slash",
			"http://127.0.0.1:8080/",
			"run-1",
			3,
			"http://127.0.0.1:8080/internal/v1/runs/run-1/attempts/3/mcp",
		),
		Entry(
			"escaped run ID",
			"http://127.0.0.1:8080",
			"run/a b?",
			7,
			"http://127.0.0.1:8080/internal/v1/runs/run%2Fa%20b%3F/attempts/7/mcp",
		),
	)

	It("reports an invalid supervisor URL", func() {
		runnerConfig.SupervisorURL = "http://[invalid"
		_, err := runnerrequest.Build(runnerrequest.BuildSpec{
			Run: run, Credentials: credentials, RunnerConfig: runnerConfig,
			Session: runnerrequest.Session{ID: run.Spec.SessionID},
		})
		Expect(err).To(MatchError(ContainSubstring("build submission MCP URL")))
	})

	It("puts the model key only in the child environment", func() {
		prepared, err := runnerrequest.Build(runnerrequest.BuildSpec{
			Run: run, Credentials: credentials, RunnerConfig: runnerConfig,
			Session:           runnerrequest.Session{ID: run.Spec.SessionID},
			ArtifactDirectory: "/workspace/artifacts/run-1",
		})
		Expect(err).NotTo(HaveOccurred())

		Expect(prepared.Environment).To(Equal([]string{
			"AXERNEL_MODEL_API_KEY=test-secret", "PATH=/usr/bin:/bin",
		}))
		Expect(string(prepared.Request)).To(HaveSuffix("\n"))
		Expect(string(prepared.Request)).NotTo(ContainSubstring("test-secret"))
		Expect(prepared.Request).To(MatchJSON(`{
			"protocolVersion":2,
			"runId":"run-1",
			"runAttempt":2,
			"sessionDirectory":"/axernel/sessions",
			"workingDirectory":"/workspace",
			"secretEnvironmentVariables":[],
			"configuration":{
				"instructions":"Complete the task.",
				"outputSchema":{"type":"object","properties":{"summary":{"type":"string"}},"required":["summary"]},
				"mcpServers":{}
			},
			"submission":{
				"url":"http://127.0.0.1:8080/internal/v1/runs/run-1/attempts/2/mcp"
			},
			"artifacts":{"directory":"/workspace/artifacts/run-1","requirements":[]},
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

	It("passes artifact requirements and the run's own directory to the runner", func() {
		mediaType := "text/markdown"
		run.Spec.Artifacts = []models.ArtifactRequirement{
			{Name: "report", FileName: "report.md", Required: true, MediaType: &mediaType},
			{Name: "notes", FileName: "notes.txt", Required: false},
		}

		prepared, err := runnerrequest.Build(runnerrequest.BuildSpec{
			Run: run, Credentials: credentials, RunnerConfig: runnerConfig,
			Session:           runnerrequest.Session{ID: run.Spec.SessionID},
			ArtifactDirectory: "/workspace/artifacts/run-1",
		})
		Expect(err).NotTo(HaveOccurred())
		var value struct {
			Artifacts json.RawMessage `json:"artifacts"`
		}
		Expect(json.Unmarshal(prepared.Request, &value)).To(Succeed())
		Expect(value.Artifacts).To(MatchJSON(`{
			"directory":"/workspace/artifacts/run-1",
			"requirements":[
				{"name":"report","fileName":"report.md","required":true,"mediaType":"text/markdown"},
				{"name":"notes","fileName":"notes.txt","required":false}
			]
		}`))
	})

	It("uses the run credential if the baseline has the same variable name", func() {
		runnerConfig.BaseEnvironment["AXERNEL_MODEL_API_KEY"] = "baseline-value"
		runnerConfig.BaseEnvironment["AXERNEL_MCP_GATEWAY_KEY"] = "stale-gateway-key"
		prepared, err := runnerrequest.Build(runnerrequest.BuildSpec{
			Run: run, Credentials: credentials, RunnerConfig: runnerConfig,
			Session: runnerrequest.Session{ID: run.Spec.SessionID},
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(prepared.Environment).To(Equal([]string{
			"AXERNEL_MODEL_API_KEY=test-secret", "PATH=/usr/bin:/bin",
		}))
		Expect(runnerConfig.BaseEnvironment["AXERNEL_MODEL_API_KEY"]).To(Equal("baseline-value"))
		Expect(runnerConfig.BaseEnvironment["AXERNEL_MCP_GATEWAY_KEY"]).To(Equal("stale-gateway-key"))
	})

	It("passes tool credentials through the environment and declares their names for redaction", func() {
		run.Spec.EnvironmentCredentials = map[string]models.CredentialReference{
			"NPM_TOKEN": {CredentialRef: "npm-key"},
			"GH_TOKEN":  {CredentialRef: "github-key"},
		}
		credentials["github-key"] = "github-secret"
		credentials["npm-key"] = "npm-secret"
		runnerConfig.BaseEnvironment["GH_TOKEN"] = "old-value"

		prepared, err := runnerrequest.Build(runnerrequest.BuildSpec{
			Run: run, Credentials: credentials, RunnerConfig: runnerConfig,
			Session: runnerrequest.Session{ID: run.Spec.SessionID},
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(prepared.Environment).To(Equal([]string{
			"AXERNEL_MODEL_API_KEY=test-secret",
			"AXERNEL_TOOL_SECRET_GH_TOKEN=github-secret",
			"AXERNEL_TOOL_SECRET_NPM_TOKEN=npm-secret",
			"GH_TOKEN=old-value",
			"PATH=/usr/bin:/bin",
		}))
		Expect(runnerConfig.BaseEnvironment["GH_TOKEN"]).To(Equal("old-value"))
		var value struct {
			SecretEnvironmentVariables []string `json:"secretEnvironmentVariables"`
		}
		Expect(json.Unmarshal(prepared.Request, &value)).To(Succeed())
		Expect(value.SecretEnvironmentVariables).To(Equal([]string{"GH_TOKEN", "NPM_TOKEN"}))
		Expect(string(prepared.Request)).NotTo(ContainSubstring("github-secret"))
		Expect(string(prepared.Request)).NotTo(ContainSubstring("npm-secret"))
	})

	It("rejects an unavailable tool credential", func() {
		run.Spec.EnvironmentCredentials = map[string]models.CredentialReference{
			"GH_TOKEN": {CredentialRef: "github-key"},
		}
		_, err := runnerrequest.Build(runnerrequest.BuildSpec{
			Run: run, Credentials: credentials, RunnerConfig: runnerConfig,
			Session: runnerrequest.Session{ID: run.Spec.SessionID},
		})
		Expect(errors.Is(err, runnerrequest.ErrEnvironmentCredentialMissing)).To(BeTrue())
	})

	It("rejects a tool credential that uses the model key variable", func() {
		run.Spec.EnvironmentCredentials = map[string]models.CredentialReference{
			"AXERNEL_MODEL_API_KEY": {CredentialRef: "github-key"},
		}
		credentials["github-key"] = "github-secret"
		_, err := runnerrequest.Build(runnerrequest.BuildSpec{
			Run: run, Credentials: credentials, RunnerConfig: runnerConfig,
			Session: runnerrequest.Session{ID: run.Spec.SessionID},
		})
		Expect(errors.Is(err, runnerrequest.ErrInvalidEnvironmentVariable)).To(BeTrue())
	})

	It("rejects an invalid tool environment variable name", func() {
		run.Spec.EnvironmentCredentials = map[string]models.CredentialReference{
			"BAD=NAME": {CredentialRef: "github-key"},
		}
		credentials["github-key"] = "github-secret"
		_, err := runnerrequest.Build(runnerrequest.BuildSpec{
			Run: run, Credentials: credentials, RunnerConfig: runnerConfig,
			Session: runnerrequest.Session{ID: run.Spec.SessionID},
		})
		Expect(errors.Is(err, runnerrequest.ErrInvalidEnvironmentVariable)).To(BeTrue())
	})

	It("connects to Bifrost with a scoped key kept out of request JSON", func() {
		run.Spec.MCPGateway = &models.MCPGateway{URL: "http://bifrost:8080/mcp", CredentialRef: "gateway-key"}
		run.Spec.EnvironmentCredentials = map[string]models.CredentialReference{
			"GH_TOKEN": {CredentialRef: "github-key"},
		}
		credentials["gateway-key"] = "gateway-secret"
		credentials["github-key"] = "github-secret"
		runnerConfig.BaseEnvironment["AXERNEL_MCP_GATEWAY_KEY"] = "old-value"

		prepared, err := runnerrequest.Build(runnerrequest.BuildSpec{
			Run: run, Credentials: credentials, RunnerConfig: runnerConfig,
			Session: runnerrequest.Session{ID: run.Spec.SessionID},
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(prepared.Environment).To(Equal([]string{
			"AXERNEL_MCP_GATEWAY_KEY=gateway-secret",
			"AXERNEL_MODEL_API_KEY=test-secret",
			"AXERNEL_TOOL_SECRET_GH_TOKEN=github-secret",
			"PATH=/usr/bin:/bin",
		}))
		Expect(runnerConfig.BaseEnvironment["AXERNEL_MCP_GATEWAY_KEY"]).To(Equal("old-value"))
		Expect(string(prepared.Request)).NotTo(ContainSubstring("gateway-secret"))
		Expect(string(prepared.Request)).NotTo(ContainSubstring("github-secret"))

		var value struct {
			SecretEnvironmentVariables []string `json:"secretEnvironmentVariables"`
			Configuration              struct {
				MCPServers json.RawMessage `json:"mcpServers"`
			} `json:"configuration"`
		}
		Expect(json.Unmarshal(prepared.Request, &value)).To(Succeed())
		Expect(value.SecretEnvironmentVariables).To(Equal([]string{"GH_TOKEN"}))
		Expect(value.Configuration.MCPServers).To(MatchJSON(`{
			"axernel": {
				"transport": "streamable-http",
				"url": "http://bifrost:8080/mcp",
				"headers": {"x-bf-vk": "${AXERNEL_MCP_GATEWAY_KEY}"},
				"continueOnError": false
			}
		}`))
	})

	It("rejects an unavailable Bifrost key", func() {
		run.Spec.MCPGateway = &models.MCPGateway{URL: "http://bifrost:8080/mcp", CredentialRef: "gateway-key"}
		_, err := runnerrequest.Build(runnerrequest.BuildSpec{
			Run: run, Credentials: credentials, RunnerConfig: runnerConfig,
			Session: runnerrequest.Session{ID: run.Spec.SessionID},
		})
		Expect(errors.Is(err, runnerrequest.ErrMCPGatewayCredentialMissing)).To(BeTrue())
	})

	It("reserves the Bifrost key variable from tool credentials", func() {
		run.Spec.EnvironmentCredentials = map[string]models.CredentialReference{
			"AXERNEL_MCP_GATEWAY_KEY": {CredentialRef: "github-key"},
		}
		credentials["github-key"] = "github-secret"
		_, err := runnerrequest.Build(runnerrequest.BuildSpec{
			Run: run, Credentials: credentials, RunnerConfig: runnerConfig,
			Session: runnerrequest.Session{ID: run.Spec.SessionID},
		})
		Expect(errors.Is(err, runnerrequest.ErrInvalidEnvironmentVariable)).To(BeTrue())
	})

	It("sends a reply as a new prompt in an existing session", func() {
		sessionID := "session-1"
		run.Spec.SessionID = &sessionID
		run.Spec.Input = models.RunInput{Reply: &models.Reply{
			ToRunID: "earlier-run",
			Answers: []models.ReplyAnswer{{QuestionID: "question-1", Value: "Use repository A"}},
		}}

		prepared, err := runnerrequest.Build(runnerrequest.BuildSpec{
			Run: run, Credentials: credentials, RunnerConfig: runnerConfig,
			Session: runnerrequest.Session{ID: run.Spec.SessionID},
		})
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

	It("requires exactly one input variant", func() {
		run.Spec.Input = models.RunInput{}
		_, err := runnerrequest.Build(runnerrequest.BuildSpec{
			Run: run, Credentials: credentials, RunnerConfig: runnerConfig,
			Session: runnerrequest.Session{ID: run.Spec.SessionID},
		})
		Expect(errors.Is(err, runnerrequest.ErrInvalidInput)).To(BeTrue())

		run.Spec.Input = models.RunInput{
			Data:  json.RawMessage(`null`),
			Reply: &models.Reply{ToRunID: "earlier-run"},
		}
		_, err = runnerrequest.Build(runnerrequest.BuildSpec{
			Run: run, Credentials: credentials, RunnerConfig: runnerConfig,
			Session: runnerrequest.Session{ID: run.Spec.SessionID},
		})
		Expect(errors.Is(err, runnerrequest.ErrInvalidInput)).To(BeTrue())
	})

	It("accepts JSON null as task data", func() {
		run.Spec.Input = models.RunInput{Data: json.RawMessage(`null`)}
		prepared, err := runnerrequest.Build(runnerrequest.BuildSpec{
			Run: run, Credentials: credentials, RunnerConfig: runnerConfig,
			Session: runnerrequest.Session{ID: run.Spec.SessionID},
		})
		Expect(err).NotTo(HaveOccurred())
		var value struct {
			Input json.RawMessage `json:"input"`
		}
		Expect(json.Unmarshal(prepared.Request, &value)).To(Succeed())
		Expect(value.Input).To(MatchJSON(`{"data":null}`))
	})

	It("maps the selected recovery session without changing the original input", func() {
		sessionID := "saved-session"
		prepared, err := runnerrequest.Build(runnerrequest.BuildSpec{
			Run: run, Credentials: credentials, RunnerConfig: runnerConfig,
			Session: runnerrequest.Session{ID: &sessionID, ResumeInterrupted: true},
		})
		Expect(err).NotTo(HaveOccurred())
		var value struct {
			SessionID         string          `json:"sessionId"`
			ResumeInterrupted bool            `json:"resumeInterrupted"`
			Input             json.RawMessage `json:"input"`
		}
		Expect(json.Unmarshal(prepared.Request, &value)).To(Succeed())
		Expect(value.SessionID).To(Equal(sessionID))
		Expect(value.ResumeInterrupted).To(BeTrue())
		Expect(value.Input).To(MatchJSON(`{"data":{"task":"write a note"}}`))
	})

	It("rejects requested skills without prepared directories", func() {
		run.Spec.Agent.Skills = []models.SkillSource{{}}
		_, err := runnerrequest.Build(runnerrequest.BuildSpec{
			Run: run, Credentials: credentials, RunnerConfig: runnerConfig,
			Session: runnerrequest.Session{ID: run.Spec.SessionID},
		})
		Expect(errors.Is(err, runnerrequest.ErrSkillsNotPrepared)).To(BeTrue())
	})

	It("maps multiple prepared directories from one skill source", func() {
		run.Spec.Agent.Skills = []models.SkillSource{{Archive: &models.SkillArchive{Path: "/axernel/skill-bundles/skills.zip"}}}
		directories := []string{"/workspace/.axernel/skills/review", "/workspace/.axernel/skills/testing"}
		prepared, err := runnerrequest.Build(runnerrequest.BuildSpec{
			Run: run, Credentials: credentials, RunnerConfig: runnerConfig,
			SkillDirectories: directories,
		})
		Expect(err).NotTo(HaveOccurred())
		var request struct {
			Configuration struct {
				Skills []string `json:"skills"`
			} `json:"configuration"`
		}
		Expect(json.Unmarshal(prepared.Request, &request)).To(Succeed())
		Expect(request.Configuration.Skills).To(Equal(directories))
	})

	It("omits skills when no directories are supplied", func() {
		prepared, err := runnerrequest.Build(runnerrequest.BuildSpec{
			Run: run, Credentials: credentials, RunnerConfig: runnerConfig,
		})
		Expect(err).NotTo(HaveOccurred())
		var request struct {
			Configuration map[string]json.RawMessage `json:"configuration"`
		}
		Expect(json.Unmarshal(prepared.Request, &request)).To(Succeed())
		Expect(request.Configuration).NotTo(HaveKey("skills"))
	})

	DescribeTable("maps attachments for task and reply inputs", func(reply, metadata bool) {
		item := models.PreparedAttachment{Name: "context", Path: "/workspace/context.txt", MediaType: "text/plain"}
		if metadata {
			size := int64(0)
			hash := strings.Repeat("a", 64)
			description := "Task context"
			item.SizeBytes, item.SHA256, item.Description = &size, &hash, &description
		}
		if reply {
			run.Spec.Input = models.RunInput{Reply: &models.Reply{
				ToRunID: "earlier-run", Answers: []models.ReplyAnswer{{QuestionID: "context", Value: "See attached file"}},
			}}
		}
		run.Spec.Input.Attachments = []models.PreparedAttachment{item}
		prepared, err := runnerrequest.Build(runnerrequest.BuildSpec{
			Run: run, Credentials: credentials, RunnerConfig: runnerConfig,
		})
		Expect(err).NotTo(HaveOccurred())
		var request struct {
			Input map[string]json.RawMessage `json:"input"`
		}
		Expect(json.Unmarshal(prepared.Request, &request)).To(Succeed())
		expected, err := json.Marshal([]models.PreparedAttachment{item})
		Expect(err).NotTo(HaveOccurred())
		Expect(request.Input["runAttachments"]).To(MatchJSON(expected))
		Expect(request.Input).NotTo(HaveKey("attachments"))
		if reply {
			expectedReply, err := json.Marshal(run.Spec.Input.Reply)
			Expect(err).NotTo(HaveOccurred())
			Expect(request.Input["reply"]).To(MatchJSON(expectedReply))
		} else {
			Expect(request.Input["data"]).To(MatchJSON(run.Spec.Input.Data))
		}
	}, Entry("task without optional metadata", false, false),
		Entry("task with optional metadata", false, true),
		Entry("reply without optional metadata", true, false),
		Entry("reply with optional metadata", true, true))

	It("omits runAttachments when no attachments are supplied", func() {
		prepared, err := runnerrequest.Build(runnerrequest.BuildSpec{
			Run: run, Credentials: credentials, RunnerConfig: runnerConfig,
		})
		Expect(err).NotTo(HaveOccurred())
		var request struct {
			Input map[string]json.RawMessage `json:"input"`
		}
		Expect(json.Unmarshal(prepared.Request, &request)).To(Succeed())
		Expect(request.Input).NotTo(HaveKey("runAttachments"))
	})

	It("requires the model credential", func() {
		_, err := runnerrequest.Build(runnerrequest.BuildSpec{Run: run, RunnerConfig: runnerConfig})
		Expect(errors.Is(err, runnerrequest.ErrModelCredentialMissing)).To(BeTrue())
	})
})
