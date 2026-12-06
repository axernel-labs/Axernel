package presenters_test

import (
	"encoding/json"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/presenters"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("presenting submission feedback", func() {
	It("returns rejection feedback without an accepted outcome", func() {
		feedback := presenters.PresentSubmissionFeedback(nil, 2, []string{"Report is missing"})
		encoded, err := json.Marshal(feedback)
		Expect(err).NotTo(HaveOccurred())
		Expect(encoded).To(MatchJSON(`{"attempt":2,"accepted":false,"errors":["Report is missing"],"attemptsRemaining":18}`))
	})

	It("maps verified artifacts into the public artifacts field", func() {
		feedback := presenters.PresentSubmissionFeedback(&models.AcceptedSubmission{
			Result: &models.AcceptedResult{
				Value: json.RawMessage(`{"summary":"Done"}`),
				VerifiedArtifacts: []models.VerifiedArtifact{
					{Name: "report", FileName: "report.md", MediaType: "text/markdown"},
					{Name: "notes", FileName: "notes.txt"},
				},
			},
		}, 1, nil)
		encoded, err := json.Marshal(feedback)
		Expect(err).NotTo(HaveOccurred())
		Expect(encoded).To(MatchJSON(`{
   "attempt":1,"accepted":true,"errors":[],"attemptsRemaining":19,
   "submission":{"kind":"result","value":{"summary":"Done"},"artifacts":[
    {"name":"report","fileName":"report.md","mediaType":"text/markdown"},
    {"name":"notes","fileName":"notes.txt"}
   ]}
  }`))
	})

	DescribeTable("preserves arbitrary result JSON, including null and large numbers",
		func(value string) {
			feedback := presenters.PresentSubmissionFeedback(&models.AcceptedSubmission{
				Result: &models.AcceptedResult{Value: json.RawMessage(value)},
			}, 20, nil)
			encoded, err := json.Marshal(feedback)
			Expect(err).NotTo(HaveOccurred())
			var response struct {
				Submission struct {
					Value     json.RawMessage `json:"value"`
					Artifacts json.RawMessage `json:"artifacts"`
				} `json:"submission"`
			}
			Expect(json.Unmarshal(encoded, &response)).To(Succeed())
			Expect(string(response.Submission.Value)).To(Equal(value))
			Expect(string(response.Submission.Artifacts)).To(Equal("[]"))
			Expect(feedback.AttemptsRemaining).To(BeZero())
		},
		Entry("null", "null"),
		Entry("large integer", "9007199254740993"),
		Entry("array", `["a","b"]`),
	)

	DescribeTable(
		"maps alternative accepted outcomes",
		func(submission models.AcceptedSubmission, expected string) {
			feedback := presenters.PresentSubmissionFeedback(&submission, 3, nil)
			Expect(feedback.Accepted).To(BeTrue())
			Expect(feedback.Errors).To(BeEmpty())
			encoded, err := json.Marshal(feedback.Submission)
			Expect(err).NotTo(HaveOccurred())
			Expect(encoded).To(MatchJSON(expected))
		},
		Entry("needs input", models.AcceptedSubmission{NeedsInput: &models.NeedsInputSubmission{
			Questions: []models.SubmissionQuestion{{ID: "repo", Prompt: "Which repository?"}},
		}}, `{"kind":"needs_input","questions":[{"id":"repo","prompt":"Which repository?"}]}`),
		Entry(
			"unable to complete",
			models.AcceptedSubmission{UnableToComplete: &models.UnableToCompleteSubmission{Reason: "Unavailable"}},
			`{"kind":"unable_to_complete","reason":"Unavailable"}`,
		),
	)
})

var _ = Describe("presenting submission state", func() {
	It("omits an absent submission and exposes the schema and counter", func() {
		state, err := presenters.PresentSubmissionState(models.Run{
			Spec:   models.RunSpec{Agent: models.AgentSpec{OutputSchema: json.RawMessage(`{"type":"object"}`)}},
			Status: models.RunStatus{SubmissionAttempts: 3},
		}, nil)
		Expect(err).NotTo(HaveOccurred())
		encoded, err := json.Marshal(state)
		Expect(err).NotTo(HaveOccurred())
		Expect(encoded).To(MatchJSON(`{"outputSchema":{"type":"object"},"maxAttempts":20,"submissionAttempts":3}`))
	})

	It("reports an invalid stored schema as a presentation error", func() {
		_, err := presenters.PresentSubmissionState(models.Run{
			ID: "run-1", Spec: models.RunSpec{Agent: models.AgentSpec{OutputSchema: json.RawMessage(`{`)}},
		}, nil)
		Expect(err).To(MatchError(ContainSubstring("decode output schema for run run-1")))
	})
})
