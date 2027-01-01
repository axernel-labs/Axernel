package services_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/axernel-labs/axernel/supervisor/internal/artifacts"
	"github.com/axernel-labs/axernel/supervisor/internal/models"
	"github.com/axernel-labs/axernel/supervisor/internal/services"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestServices(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Supervisor Services")
}

var _ = Describe("validating submission candidates", func() {
	var validator *services.SubmissionValidator
	BeforeEach(func() {
		var err error
		validator, err = services.NewSubmissionValidator(json.RawMessage(`{
   "type":"object", "properties":{"summary":{"type":"string"}},
   "required":["summary"], "additionalProperties":false
  }`), artifactVerifier(GinkgoT().TempDir()))
		Expect(err).NotTo(HaveOccurred())
	})

	DescribeTable("validates result.value against the configured schema",
		func(value string, valid bool) {
			problems := validationProblems(
				validator,
				models.SubmissionCandidate{Result: &models.ResultCandidate{Value: json.RawMessage(value)}},
			)
			if valid {
				Expect(problems).To(BeEmpty())
			} else {
				Expect(problems).NotTo(BeEmpty())
			}
		},
		Entry("valid result", `{"summary":"Done"}`, true),
		Entry("wrong type", `{"summary":42}`, false),
		Entry("required field missing", `{}`, false),
		Entry("additional field", `{"summary":"Done","extra":true}`, false),
		Entry("malformed JSON", `{`, false),
		Entry("missing value", ``, false),
		Entry("null violates the object schema", `null`, false),
	)

	It("returns schema feedback identifying the invalid field", func() {
		problems := validationProblems(
			validator,
			models.SubmissionCandidate{Result: &models.ResultCandidate{Value: json.RawMessage(`{"summary":42}`)}},
		)
		Expect(problems).To(HaveLen(1))
		Expect(problems[0]).To(ContainSubstring("summary"))
		Expect(problems[0]).To(ContainSubstring("string"))
	})

	It("requires exactly one candidate variant", func() {
		Expect(validationProblems(validator, models.SubmissionCandidate{})).To(Equal([]string{"Submit exactly one outcome."}))
		Expect(validationProblems(validator, models.SubmissionCandidate{
			Result:           &models.ResultCandidate{Value: json.RawMessage(`{"summary":"Done"}`)},
			UnableToComplete: &models.UnableToCompleteSubmission{Reason: "Unavailable"},
		})).To(Equal([]string{"Submit exactly one outcome."}))
	})

	DescribeTable(
		"validates questions",
		func(questions []models.SubmissionQuestion, expected []string) {
			problems := validationProblems(
				validator,
				models.SubmissionCandidate{NeedsInput: &models.NeedsInputSubmission{Questions: questions}},
			)
			Expect(problems).To(Equal(expected))
		},
		Entry("valid question", []models.SubmissionQuestion{{ID: "repo", Prompt: "Which repository?"}}, nil),
		Entry("no questions", nil, []string{"needs_input must contain between 1 and 10 questions."}),
		Entry(
			"blank fields",
			[]models.SubmissionQuestion{{ID: " ", Prompt: "\t"}},
			[]string{"Question 1 needs an ID.", "Question 1 needs a prompt."},
		),
		Entry(
			"duplicate IDs",
			[]models.SubmissionQuestion{{ID: "repo", Prompt: "Which repository?"}, {ID: "repo", Prompt: "Which branch?"}},
			[]string{`Question ID "repo" is duplicated.`},
		),
	)

	It("allows ten questions and rejects eleven", func() {
		questions := make([]models.SubmissionQuestion, 11)
		for i := range questions {
			questions[i] = models.SubmissionQuestion{ID: fmt.Sprintf("question-%d", i), Prompt: "Which value?"}
		}
		Expect(
			validationProblems(
				validator,
				models.SubmissionCandidate{NeedsInput: &models.NeedsInputSubmission{Questions: questions[:10]}},
			),
		).To(BeEmpty())
		Expect(
			validationProblems(
				validator,
				models.SubmissionCandidate{NeedsInput: &models.NeedsInputSubmission{Questions: questions}},
			),
		).To(Equal([]string{"needs_input must contain between 1 and 10 questions."}))
	})

	DescribeTable("validates the unable-to-complete reason by character count",
		func(reason string, valid bool) {
			problems := validationProblems(
				validator,
				models.SubmissionCandidate{UnableToComplete: &models.UnableToCompleteSubmission{Reason: reason}},
			)
			if valid {
				Expect(problems).To(BeEmpty())
			} else {
				Expect(problems).NotTo(BeEmpty())
			}
		},
		Entry("valid reason", "The required resource is unavailable.", true),
		Entry("blank reason", " \n", false),
		Entry("Unicode at the limit", strings.Repeat("界", 4096), true),
		Entry("over the limit", strings.Repeat("界", 4097), false),
	)
})

var _ = Describe("compiling a submission output schema", func() {
	DescribeTable("rejects an invalid or externally referenced schema",
		func(schema string) {
			validator, err := services.NewSubmissionValidator(
				json.RawMessage(schema),
				artifactVerifier(GinkgoT().TempDir()),
			)
			Expect(err).To(HaveOccurred())
			Expect(validator).To(BeNil())
		},
		Entry("invalid JSON", `{`),
		Entry("invalid type keyword", `{"type":42}`),
		Entry("external URL", `{"$ref":"https://example.invalid/schema.json"}`),
		Entry("external file", `{"$ref":"file:///tmp/schema.json"}`),
	)

	It("resolves definitions inside the supplied schema", func() {
		validator, err := services.NewSubmissionValidator(json.RawMessage(`{
   "$defs":{"summary":{"type":"string"}},
   "type":"object", "properties":{"summary":{"$ref":"#/$defs/summary"}}, "required":["summary"]
  }`), artifactVerifier(GinkgoT().TempDir()))
		Expect(err).NotTo(HaveOccurred())
		Expect(
			validationProblems(
				validator,
				models.SubmissionCandidate{Result: &models.ResultCandidate{Value: json.RawMessage(`{"summary":"Done"}`)}},
			),
		).To(BeEmpty())
		Expect(
			validationProblems(
				validator,
				models.SubmissionCandidate{Result: &models.ResultCandidate{Value: json.RawMessage(`{"summary":42}`)}},
			),
		).NotTo(BeEmpty())
	})

	It("permits null when the schema allows it", func() {
		validator, err := services.NewSubmissionValidator(
			json.RawMessage(`{"type":"null"}`),
			artifactVerifier(GinkgoT().TempDir()),
		)
		Expect(err).NotTo(HaveOccurred())
		Expect(
			validationProblems(
				validator,
				models.SubmissionCandidate{Result: &models.ResultCandidate{Value: json.RawMessage(`null`)}},
			),
		).To(BeEmpty())
	})
})

func artifactVerifier(root string) artifacts.ArtifactVerifier {
	return artifacts.NewFilesystemVerifier(artifacts.NewRunDirectories(artifacts.RunDirectoriesSpec{Root: root}))
}

// Content-only cases have no artifact requirements.
func validationProblems(validator *services.SubmissionValidator, candidate models.SubmissionCandidate) []string {
	GinkgoHelper()
	_, problems, err := validator.Validate(models.Run{ID: "run-1"}, candidate)
	Expect(err).NotTo(HaveOccurred())
	return problems
}

var _ = Describe("validating a result's artifacts", func() {
	const runID = "run-1"

	runRequiringReport := func() models.Run {
		return models.Run{
			ID: runID,
			Spec: models.RunSpec{
				Artifacts: []models.ArtifactRequirement{
					{Name: "report", FileName: "report.md", Required: true},
				},
			},
		}
	}

	It("returns missing-file feedback and then verified metadata after repair", func() {
		root := GinkgoT().TempDir()
		validator, err := services.NewSubmissionValidator(
			json.RawMessage(`{"type":"object"}`),
			artifactVerifier(root),
		)
		Expect(err).NotTo(HaveOccurred())
		run := runRequiringReport()
		candidate := models.SubmissionCandidate{Result: &models.ResultCandidate{Value: json.RawMessage(`{}`)}}
		verified, problems, err := validator.Validate(run, candidate)
		Expect(err).NotTo(HaveOccurred())
		Expect(verified).To(BeEmpty())
		Expect(problems).To(Equal([]string{`Required artifact "report" is missing at "report.md".`}))
		Expect(os.Mkdir(filepath.Join(root, runID), 0700)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(root, runID, "report.md"), nil, 0600)).To(Succeed())
		verified, problems, err = validator.Validate(run, candidate)
		Expect(err).NotTo(HaveOccurred())
		Expect(problems).To(BeEmpty())
		Expect(verified).To(Equal([]models.VerifiedArtifact{{Name: "report", FileName: "report.md"}}))
	})

	It("checks the schema before inspecting files and preserves inspection errors", func() {
		path := filepath.Join(GinkgoT().TempDir(), "not-a-directory")
		Expect(os.WriteFile(path, nil, 0600)).To(Succeed())
		validator, err := services.NewSubmissionValidator(
			json.RawMessage(`{"type":"object"}`),
			artifactVerifier(path),
		)
		Expect(err).NotTo(HaveOccurred())
		run := runRequiringReport()
		candidate := models.SubmissionCandidate{Result: &models.ResultCandidate{Value: json.RawMessage(`42`)}}
		_, problems, err := validator.Validate(run, candidate)
		Expect(err).NotTo(HaveOccurred())
		Expect(problems).To(HaveLen(1))
		Expect(problems[0]).To(ContainSubstring("output schema"))
		candidate.Result.Value = json.RawMessage(`{}`)
		_, problems, err = validator.Validate(run, candidate)
		Expect(err).To(MatchError(ContainSubstring("open artifact directory")))
		Expect(problems).To(BeEmpty())
	})
})
