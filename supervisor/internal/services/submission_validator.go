package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/axernel-labs/axernel/supervisor/internal/artifacts"
	"github.com/axernel-labs/axernel/supervisor/internal/models"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

const (
	outputSchemaID                  = "urn:axernel:output-schema"
	maxSubmissionQuestions          = 10
	maxUnableToCompleteReasonLength = 4096
)

type SubmissionValidator struct {
	outputSchema     *jsonschema.Schema
	artifactVerifier artifacts.ArtifactVerifier
}

func NewSubmissionValidator(
	outputSchema json.RawMessage,
	artifactVerifier artifacts.ArtifactVerifier,
) (*SubmissionValidator, error) {
	document, err := jsonschema.UnmarshalJSON(bytes.NewReader(outputSchema))
	if err != nil {
		return nil, fmt.Errorf("decode output schema: %w", err)
	}

	compiler := jsonschema.NewCompiler()
	compiler.DefaultDraft(jsonschema.Draft2020)
	// The assignment supplies the schema; only references within it are resolved.
	compiler.UseLoader(jsonschema.SchemeURLLoader{})
	if err := compiler.AddResource(outputSchemaID, document); err != nil {
		return nil, fmt.Errorf("register output schema: %w", err)
	}
	schema, err := compiler.Compile(outputSchemaID)
	if err != nil {
		return nil, fmt.Errorf("compile output schema: %w", err)
	}
	return &SubmissionValidator{outputSchema: schema, artifactVerifier: artifactVerifier}, nil
}

// Validate checks content and artifacts. It does not accept or store the submission.
func (v *SubmissionValidator) Validate(
	run models.Run,
	candidate models.SubmissionCandidate,
) (
	verified []models.VerifiedArtifact,
	problems []string,
	err error,
) {
	variants := 0
	for _, present := range []bool{
		candidate.Result != nil,
		candidate.NeedsInput != nil,
		candidate.UnableToComplete != nil,
	} {
		if present {
			variants++
		}
	}
	if variants != 1 {
		return nil, []string{"Submit exactly one outcome."}, nil
	}

	switch {
	case candidate.Result != nil:
		if problems := v.validateResult(*candidate.Result); len(problems) > 0 {
			return nil, problems, nil
		}

		if policy := run.Spec.DynamicArtifacts; policy != nil {
			return v.artifactVerifier.VerifyDynamicArtifacts(run.ID, *policy)
		}
		return v.artifactVerifier.VerifyArtifacts(run.ID, run.Spec.Artifacts)

	case candidate.NeedsInput != nil:
		return nil, v.validateQuestions(candidate.NeedsInput.Questions), nil
	case candidate.UnableToComplete != nil:
		return nil, v.validateUnableToComplete(candidate.UnableToComplete.Reason), nil
	default:
		return nil, nil, nil
	}
}

func (v *SubmissionValidator) validateResult(result models.ResultCandidate) []string {
	value, err := jsonschema.UnmarshalJSON(bytes.NewReader(result.Value))
	if err != nil {
		return []string{"result.value must contain valid JSON."}
	}
	if err := v.outputSchema.Validate(value); err != nil {
		return []string{fmt.Sprintf("result.value does not match the output schema: %v", err)}
	}
	return nil
}

func (v *SubmissionValidator) validateQuestions(questions []models.SubmissionQuestion) []string {
	if len(questions) == 0 || len(questions) > maxSubmissionQuestions {
		return []string{fmt.Sprintf("needs_input must contain between 1 and %d questions.", maxSubmissionQuestions)}
	}

	var problems []string
	seenIDs := make(map[string]bool, len(questions))
	for index, question := range questions {
		switch {
		case strings.TrimSpace(question.ID) == "":
			problems = append(problems, fmt.Sprintf("Question %d needs an ID.", index+1))
		case seenIDs[question.ID]:
			problems = append(problems, fmt.Sprintf("Question ID %q is duplicated.", question.ID))
		default:
			seenIDs[question.ID] = true
		}
		if strings.TrimSpace(question.Prompt) == "" {
			problems = append(problems, fmt.Sprintf("Question %d needs a prompt.", index+1))
		}
	}
	return problems
}

func (v *SubmissionValidator) validateUnableToComplete(reason string) []string {
	switch {
	case strings.TrimSpace(reason) == "":
		return []string{"unable_to_complete requires a reason."}
	case utf8.RuneCountInString(reason) > maxUnableToCompleteReasonLength:
		return []string{fmt.Sprintf("unable_to_complete.reason must not exceed %d characters.", maxUnableToCompleteReasonLength)}
	default:
		return nil
	}
}
