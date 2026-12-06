package converters_test

import (
	"encoding/json"
	"testing"

	api "github.com/Stackdome/Axernel-Strands/apis/supervisor"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/converters"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestConverters(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Supervisor Converters")
}

var _ = Describe("converting submission candidates", func() {
	DescribeTable(
		"maps the decoded API variant to its internal type",
		func(body string, expected models.SubmissionCandidate) {
			var source api.SubmissionCandidate
			Expect(json.Unmarshal([]byte(body), &source)).To(Succeed())
			candidate, err := converters.ToSubmissionCandidate(source)
			Expect(err).NotTo(HaveOccurred())
			Expect(candidate).To(Equal(expected))
		},
		Entry("result", `{"kind":"result","value":{"summary":"Done"}}`, models.SubmissionCandidate{
			Result: &models.ResultCandidate{Value: json.RawMessage(`{"summary":"Done"}`)},
		}),
		Entry("null result", `{"kind":"result","value":null}`, models.SubmissionCandidate{
			Result: &models.ResultCandidate{Value: json.RawMessage(`null`)},
		}),
		Entry(
			"needs input",
			`{"kind":"needs_input","questions":[{"id":"repo","prompt":"Which repository?"}]}`,
			models.SubmissionCandidate{
				NeedsInput: &models.NeedsInputSubmission{
					Questions: []models.SubmissionQuestion{{ID: "repo", Prompt: "Which repository?"}},
				},
			},
		),
		Entry("unable to complete", `{"kind":"unable_to_complete","reason":"Unavailable"}`, models.SubmissionCandidate{
			UnableToComplete: &models.UnableToCompleteSubmission{Reason: "Unavailable"},
		}),
	)

	DescribeTable(
		"rejects invalid API variants",
		func(source api.SubmissionCandidate) {
			_, err := converters.ToSubmissionCandidate(source)
			Expect(err).To(MatchError(converters.ErrInvalidSubmissionCandidate))
		},
		Entry("no variant", api.SubmissionCandidate{}),
		Entry("multiple variants", api.SubmissionCandidate{
			ResultCandidate:     &api.ResultCandidate{Kind: models.SubmissionKindResult},
			NeedsInputCandidate: &api.NeedsInputCandidate{Kind: models.SubmissionKindNeedsInput},
		}),
		Entry(
			"wrong kind for result",
			api.SubmissionCandidate{ResultCandidate: &api.ResultCandidate{Kind: models.SubmissionKindNeedsInput}},
		),
		Entry(
			"wrong kind for needs input",
			api.SubmissionCandidate{NeedsInputCandidate: &api.NeedsInputCandidate{Kind: models.SubmissionKindResult}},
		),
		Entry(
			"unknown kind",
			api.SubmissionCandidate{UnableToCompleteCandidate: &api.UnableToCompleteCandidate{Kind: "unknown"}},
		),
	)

	It("leaves content validation to the service", func() {
		candidate, err := converters.ToSubmissionCandidate(api.SubmissionCandidate{
			NeedsInputCandidate: &api.NeedsInputCandidate{
				Kind:      models.SubmissionKindNeedsInput,
				Questions: []api.Question{{Id: "", Prompt: ""}},
			},
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(candidate.NeedsInput.Questions).To(Equal([]models.SubmissionQuestion{{}}))
	})

	It("preserves explicitly decoded JSON numbers", func() {
		candidate, err := converters.ToSubmissionCandidate(api.SubmissionCandidate{
			ResultCandidate: &api.ResultCandidate{Kind: models.SubmissionKindResult, Value: json.Number("9007199254740993")},
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(string(candidate.Result.Value)).To(Equal("9007199254740993"))
	})

	It("returns an error when a programmatic value cannot be encoded as JSON", func() {
		_, err := converters.ToSubmissionCandidate(api.SubmissionCandidate{
			ResultCandidate: &api.ResultCandidate{Kind: models.SubmissionKindResult, Value: make(chan int)},
		})
		Expect(err).To(HaveOccurred())
	})
})
