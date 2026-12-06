package submissionmcp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"testing"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestSubmissionMCP(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Submission MCP Suite")
}

type fakeSubmissionService struct {
	submit func(context.Context, string, int, models.SubmissionCandidate) (*models.AcceptedSubmission, int, []string, error)
}

func (f *fakeSubmissionService) Get(context.Context, string) (models.Run, *models.AcceptedSubmission, error) {
	panic("the MCP handler must not load submission state")
}

func (f *fakeSubmissionService) Submit(
	ctx context.Context,
	runID string,
	runAttempt int,
	candidate models.SubmissionCandidate,
) (*models.AcceptedSubmission, int, []string, error) {
	return f.submit(ctx, runID, runAttempt, candidate)
}

var _ = Describe("Submission MCP over HTTP", func() {
	var session *mcp.ClientSession
	var service *fakeSubmissionService
	outputSchema := json.RawMessage(`{"type":"object","properties":{"summary":{"type":"string"}},"required":["summary"]}`)

	BeforeEach(func() {
		service = &fakeSubmissionService{}
		handler, err := NewHandler(HandlerSpec{
			RunID: "run-123", RunAttempt: 2, OutputSchema: outputSchema, Service: service,
		})
		Expect(err).NotTo(HaveOccurred())
		server := httptest.NewServer(handler)
		DeferCleanup(server.Close)
		client := mcp.NewClient(&mcp.Implementation{Name: "test-runner", Version: "1"}, nil)
		session, err = client.Connect(context.Background(), &mcp.StreamableClientTransport{Endpoint: server.URL}, nil)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() { Expect(session.Close()).To(Succeed()) })
	})

	call := func(arguments string) *mcp.CallToolResult {
		result, err := session.CallTool(
			context.Background(),
			&mcp.CallToolParams{Name: toolName, Arguments: json.RawMessage(arguments)},
		)
		Expect(err).NotTo(HaveOccurred())
		return result
	}
	feedbackFrom := func(result *mcp.CallToolResult) submissionFeedback {
		Expect(result.Content).To(HaveLen(1))
		text, ok := result.Content[0].(*mcp.TextContent)
		Expect(ok).To(BeTrue())
		var feedback submissionFeedback
		Expect(json.Unmarshal([]byte(text.Text), &feedback)).To(Succeed())
		return feedback
	}

	It("discovers the submission tool and its configured result schema", func() {
		result, err := session.ListTools(context.Background(), nil)
		Expect(err).NotTo(HaveOccurred())
		Expect(result.Tools).To(HaveLen(1))
		Expect(result.Tools[0].Name).To(Equal(toolName))
		encoded, err := json.Marshal(result.Tools[0].InputSchema)
		Expect(err).NotTo(HaveOccurred())
		var schema openapi3.Schema
		Expect(json.Unmarshal(encoded, &schema)).To(Succeed())
		Expect(schema.OneOf).To(HaveLen(3))
		value, err := json.Marshal(schema.OneOf[0].Value.Properties["value"])
		Expect(err).NotTo(HaveOccurred())
		Expect(value).To(MatchJSON(outputSchema))
		Expect(string(encoded)).NotTo(ContainSubstring("#/components/"))
		questions := schema.OneOf[1].Value.Properties["questions"].Value
		Expect(questions.MinItems).To(Equal(uint64(1)))
		Expect(*questions.MaxItems).To(Equal(uint64(10)))
		Expect(questions.Items.Value.Required).To(ConsistOf("id", "prompt"))
		reason := schema.OneOf[2].Value.Properties["reason"].Value
		Expect(reason.MinLength).To(Equal(uint64(1)))
		Expect(*reason.MaxLength).To(Equal(uint64(4096)))

	})

	DescribeTable(
		"forwards the candidate and binds the run identity",
		func(arguments string, expected models.SubmissionCandidate) {
			service.submit = func(
				_ context.Context,
				runID string,
				runAttempt int,
				candidate models.SubmissionCandidate,
			) (*models.AcceptedSubmission, int, []string, error) {
				Expect(runID).To(Equal("run-123"))
				Expect(runAttempt).To(Equal(2))
				Expect(candidate).To(Equal(expected))
				return &models.AcceptedSubmission{}, 1, nil, nil
			}
			result := call(arguments)
			Expect(result.IsError).To(BeFalse())
			feedback := feedbackFrom(result)
			Expect(feedback.Accepted).To(BeTrue())
			Expect(feedback.Attempt).To(Equal(1))
			Expect(feedback.MaxAttempts).To(Equal(20))
			Expect(feedback.AttemptsRemaining).To(Equal(19))
			Expect(feedback.Errors).To(BeEmpty())
			Expect(feedback.Guidance).To(ContainSubstring("Stop using tools"))
		},
		Entry(
			"result preserves large numbers",
			`{"kind":"result","value":{"number":9007199254740993}}`,
			models.SubmissionCandidate{Result: &models.ResultCandidate{Value: json.RawMessage(`{"number":9007199254740993}`)}},
		),
		Entry(
			"result preserves explicit null",
			`{"kind":"result","value":null}`,
			models.SubmissionCandidate{Result: &models.ResultCandidate{Value: json.RawMessage(`null`)}},
		),
		Entry(
			"needs input",
			`{"kind":"needs_input","questions":[{"id":"repo","prompt":"Which repository?"}]}`,
			models.SubmissionCandidate{
				NeedsInput: &models.NeedsInputSubmission{
					Questions: []models.SubmissionQuestion{{ID: "repo", Prompt: "Which repository?"}},
				},
			},
		),
		Entry(
			"unable to complete",
			`{"kind":"unable_to_complete","reason":"Resource unavailable"}`,
			models.SubmissionCandidate{UnableToComplete: &models.UnableToCompleteSubmission{Reason: "Resource unavailable"}},
		),
	)

	It("returns repair feedback from the service", func() {
		service.submit = func(
			context.Context, string, int, models.SubmissionCandidate,
		) (*models.AcceptedSubmission, int, []string, error) {
			return nil, 2, []string{"Required artifact is missing."}, nil
		}
		result := call(`{"kind":"result","value":{}}`)
		Expect(result.IsError).To(BeTrue())
		feedback := feedbackFrom(result)
		Expect(feedback.Accepted).To(BeFalse())
		Expect(feedback.Errors).To(Equal([]string{"Required artifact is missing."}))
		Expect(feedback.AttemptsRemaining).To(Equal(18))
		Expect(feedback.Guidance).To(ContainSubstring("submit again"))
	})

	It("tells the agent to stop retrying after the attempt limit", func() {
		service.submit = func(
			context.Context, string, int, models.SubmissionCandidate,
		) (*models.AcceptedSubmission, int, []string, error) {
			return nil, 20, []string{"Submission attempt limit reached."}, nil
		}
		feedback := feedbackFrom(call(`{"kind":"result","value":{}}`))
		Expect(feedback.AttemptsRemaining).To(BeZero())
		Expect(feedback.Guidance).To(ContainSubstring("Do not retry"))
	})

	It("returns service failures as MCP tool errors", func() {
		service.submit = func(
			context.Context, string, int, models.SubmissionCandidate,
		) (*models.AcceptedSubmission, int, []string, error) {
			return nil, 0, nil, errors.New("storage unavailable")
		}
		result := call(`{"kind":"result","value":{}}`)
		Expect(result.IsError).To(BeTrue())
		Expect(result.Content[0].(*mcp.TextContent).Text).To(ContainSubstring("storage unavailable"))
	})

	It("rejects unknown outcomes without calling the service", func() {
		result := call(`{"kind":"unknown"}`)
		Expect(result.IsError).To(BeTrue())
		Expect(result.Content[0].(*mcp.TextContent).Text).To(ContainSubstring("unsupported submission kind"))
	})
})

var _ = Describe("Run-specific tool schemas", func() {
	It("preserves the raw output schema without changing subsequent runs", func() {
		first := json.RawMessage(`{"type":"integer","minimum":9007199254740993}`)
		firstSchema, err := buildInputSchema(first)
		Expect(err).NotTo(HaveOccurred())
		secondSchema, err := buildInputSchema(json.RawMessage(`{"type":"string"}`))
		Expect(err).NotTo(HaveOccurred())
		firstJSON, err := json.Marshal(firstSchema)
		Expect(err).NotTo(HaveOccurred())
		secondJSON, err := json.Marshal(secondSchema)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(firstJSON)).To(ContainSubstring(`"minimum":9007199254740993`))
		Expect(string(secondJSON)).NotTo(ContainSubstring("minimum"))
	})
})
