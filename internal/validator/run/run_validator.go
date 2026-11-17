package run

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/internal/validator"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"k8s.io/apimachinery/pkg/api/meta"
)

const (
	inputSchemaID     = "urn:axernel:run-input-schema"
	maxReplyAnswers   = 128
	maxRunAttachments = 20
)

type RunValidatorSpec struct {
	RunStore stores.RunStore
}

type runValidator struct {
	runsStore stores.RunStore
}

func NewRunValidator(spec RunValidatorSpec) validator.RunValidator {
	return &runValidator{
		runsStore: spec.RunStore,
	}
}

func (v *runValidator) ValidateTimeoutMinutes(timeoutMinutes *int32) error {
	if timeoutMinutes != nil && *timeoutMinutes <= 0 {
		return apperrors.InvalidRequest("Timeout minutes must be positive.")
	}
	return nil
}

func (v *runValidator) ValidateCreateInput(
	ctx context.Context,
	sessionID string,
	idempotencyKey string,
	input validator.RunInput,
	inputSchema json.RawMessage,
) error {
	if strings.TrimSpace(idempotencyKey) == "" {
		return apperrors.InvalidRequest("Idempotency key is required.")
	}

	if err := validateAttachments(input.Attachments); err != nil {
		return err
	}

	hasData := len(input.Data) > 0
	hasReply := input.Reply != nil

	switch {
	case hasData && hasReply:
		return apperrors.InvalidRequest("Provide either task data or a reply, not both.")
	case hasData:
		return validateTaskData(input.Data, inputSchema)
	case hasReply:
		return v.validateReply(ctx, sessionID, *input.Reply)
	default:
		return apperrors.InvalidRequest("Task data or a reply is required.")
	}
}

func validateAttachments(attachments []validator.RunAttachmentInput) error {
	if len(attachments) > maxRunAttachments {
		return apperrors.InvalidRequest("A run can contain at most 20 attachments.")
	}

	fileIDs := make(map[string]struct{}, len(attachments))

	for _, attachment := range attachments {
		if strings.TrimSpace(attachment.FileID) == "" {
			return apperrors.InvalidRequest("Attachment file ID is required.")
		}

		if _, exists := fileIDs[attachment.FileID]; exists {
			return apperrors.InvalidRequest(
				fmt.Sprintf("Attachment file %q is included more than once.", attachment.FileID),
			)
		}

		fileIDs[attachment.FileID] = struct{}{}
	}

	return nil
}

func validateTaskData(data json.RawMessage, inputSchema json.RawMessage) error {
	value, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		return &apperrors.Error{
			Code:    apperrors.CodeInvalidRequest,
			Message: "Task data must be valid JSON.",
			Cause:   err,
		}
	}

	if len(inputSchema) == 0 {
		return nil
	}

	schema, err := compileInputSchema(inputSchema)
	if err != nil {
		return apperrors.Internal("Could not load the agent input schema.", err)
	}

	if err := schema.Validate(value); err != nil {
		return &apperrors.Error{
			Code:    apperrors.CodeInvalidRequest,
			Message: "Run input does not match the agent input schema.",
			Cause:   err,
		}
	}

	return nil
}

func compileInputSchema(raw json.RawMessage) (*jsonschema.Schema, error) {
	document, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("decode input schema: %w", err)
	}

	compiler := jsonschema.NewCompiler()
	compiler.DefaultDraft(jsonschema.Draft2020)
	compiler.UseLoader(jsonschema.SchemeURLLoader{})

	if err := compiler.AddResource(inputSchemaID, document); err != nil {
		return nil, fmt.Errorf("register input schema: %w", err)
	}

	schema, err := compiler.Compile(inputSchemaID)
	if err != nil {
		return nil, fmt.Errorf("compile input schema: %w", err)
	}

	return schema, nil
}

func (v *runValidator) validateReply(ctx context.Context, sessionID string, reply models.RunReply) error {
	if err := validateReplyFields(reply); err != nil {
		return err
	}

	targetRun, err := v.runsStore.Get(ctx, reply.ToRunID)
	if err != nil {
		return err
	}

	if targetRun.SessionID != sessionID {
		return apperrors.NotFound("Reply target run not found.")
	}

	if err := validateReplyTarget(targetRun); err != nil {
		return err
	}

	return validateAnswerQuestionIDs(reply.Answers, targetRun.Status.Submission.NeedsInput.Questions)
}

func validateReplyFields(reply models.RunReply) error {
	switch {
	case strings.TrimSpace(reply.ToRunID) == "":
		return apperrors.InvalidRequest("Reply target run ID is required.")
	case len(reply.Answers) == 0:
		return apperrors.InvalidRequest("At least one reply answer is required.")
	case len(reply.Answers) > maxReplyAnswers:
		return apperrors.InvalidRequest("A reply can contain at most 128 answers.")
	}

	questionIDs := make(map[string]struct{}, len(reply.Answers))
	for _, answer := range reply.Answers {
		if strings.TrimSpace(answer.QuestionID) == "" {
			return apperrors.InvalidRequest("Reply question ID is required.")
		}
		if strings.TrimSpace(answer.Value) == "" {
			return apperrors.InvalidRequest("Reply answer must not be blank.")
		}
		if _, exists := questionIDs[answer.QuestionID]; exists {
			return apperrors.InvalidRequest(fmt.Sprintf("Duplicate answer for question %q.", answer.QuestionID))
		}
		questionIDs[answer.QuestionID] = struct{}{}
	}
	return nil
}

func validateReplyTarget(run *models.Run) error {
	completed := meta.IsStatusConditionTrue(run.Status.Conditions, models.RunCompletedCondition)
	failed := meta.IsStatusConditionTrue(run.Status.Conditions, models.RunFailedCondition)

	switch {
	case !completed || failed:
		return apperrors.InvalidRequest("Reply target must be a successfully completed run.")
	case run.Status.Submission == nil || run.Status.Submission.NeedsInput == nil:
		return apperrors.InvalidRequest("Reply target did not request input.")
	default:
		return nil
	}
}

func validateAnswerQuestionIDs(answers []models.RunReplyAnswer, questions []models.RunQuestion) error {
	questionIDs := make(map[string]struct{}, len(questions))
	for _, question := range questions {
		questionIDs[question.ID] = struct{}{}
	}

	for _, answer := range answers {
		if _, exists := questionIDs[answer.QuestionID]; !exists {
			return apperrors.InvalidRequest(fmt.Sprintf(
				"Question %q does not exist in the reply target run.", answer.QuestionID,
			))
		}
	}
	return nil
}
