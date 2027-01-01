package axernel

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"iter"
	"maps"
	"net/url"
	"slices"
	"time"

	"github.com/axernel-labs/axernel/sdk/go/api"
)

const runPollInterval = time.Second

type RunPhase string

const (
	RunPending    RunPhase = "Pending"
	RunPreparing  RunPhase = "Preparing"
	RunRunning    RunPhase = "Running"
	RunPublishing RunPhase = "Publishing"
	RunCompleted  RunPhase = "Completed"
	RunFailed     RunPhase = "Failed"
	RunCancelled  RunPhase = "Cancelled"
)

// Run has at most one of Result, NeedsInput, Unable and Failure set.
type Run struct {
	ID                 string
	SessionID          string
	Phase              RunPhase
	Result             json.RawMessage
	NeedsInput         *RunNeedsInput
	Unable             *RunUnable
	Failure            *RunFailure
	Artifacts          []*Artifact
	Usage              *RunUsage
	CreatedAt          time.Time
	ExecutionStartedAt *time.Time
	CompletedAt        *time.Time

	runs *Runs
}

type RunNeedsInput struct {
	Questions []RunQuestion
}

type RunQuestion struct {
	ID     string
	Prompt string
}

type RunUnable struct {
	Reason string
}

type RunFailure struct {
	Code    string
	Message string
}

type RunUsageState string

const (
	UsagePending     RunUsageState = "pending"
	UsageRecorded    RunUsageState = "recorded"
	UsageUnavailable RunUsageState = "unavailable"
)

// RunUsage is final once State is UsageRecorded, which can be shortly after the run ends.
type RunUsage struct {
	State        RunUsageState
	InputTokens  int64
	OutputTokens int64
	// CostUSD is a decimal number, or empty when the model has no known price.
	CostUSD string
}

type RunParams struct {
	// Input must match the agent's input schema.
	Input          any
	Attachments    []Attachment
	MCPCredentials []MCPCredentials
	// ReplacePendingInput starts this task while the session waits for a reply. The question is dropped.
	ReplacePendingInput bool
	TimeoutMinutes      int
	// IdempotencyKey is generated when empty. Set it to repeat a request safely after a restart.
	IdempotencyKey string
}

type ReplyParams struct {
	// Answers maps each question's ID to its answer.
	Answers        map[string]string
	Attachments    []Attachment
	MCPCredentials []MCPCredentials
	TimeoutMinutes int
	IdempotencyKey string
}

type Runs struct {
	api       *api.APIClient
	projectID string
	sessionID string
}

func (r *Run) path() string {
	return "/api/v1/projects/" + url.PathEscape(r.runs.projectID) +
		"/sessions/" + url.PathEscape(r.SessionID) +
		"/runs/" + url.PathEscape(r.ID)
}

func (r *Runs) Create(ctx context.Context, params RunParams) (*Run, error) {
	data, err := json.Marshal(params.Input)
	if err != nil {
		return nil, fmt.Errorf("encode run input: %w", err)
	}
	input := api.RunDataInputRequestAsRunInputRequest(&api.RunDataInputRequest{
		Data:        data,
		Attachments: attachmentInputs(params.Attachments),
	})
	request := api.CreateRunRequest{
		Input:          input,
		McpCredentials: mcpCredentials(params.MCPCredentials),
		TimeoutMinutes: optionalNumber(params.TimeoutMinutes),
	}
	if params.ReplacePendingInput {
		request.SetReplacePendingInput(true)
	}
	return r.create(ctx, request, params.IdempotencyKey)
}

// Reply answers the questions of a run that needs input. It returns the new run that continues the task.
func (r *Run) Reply(ctx context.Context, params ReplyParams) (*Run, error) {
	answers := make([]api.RunReplyAnswer, 0, len(params.Answers))
	for _, questionID := range slices.Sorted(maps.Keys(params.Answers)) {
		answers = append(answers, *api.NewRunReplyAnswer(questionID, params.Answers[questionID]))
	}
	input := api.RunReplyInputRequestAsRunInputRequest(&api.RunReplyInputRequest{
		Reply:       api.RunReply{ToRunId: r.ID, Answers: answers},
		Attachments: attachmentInputs(params.Attachments),
	})
	request := api.CreateRunRequest{
		Input:          input,
		McpCredentials: mcpCredentials(params.MCPCredentials),
		TimeoutMinutes: optionalNumber(params.TimeoutMinutes),
	}
	return r.runs.create(ctx, request, params.IdempotencyKey)
}

func (r *Runs) Get(ctx context.Context, runID string) (*Run, error) {
	run, response, err := r.api.RunsApi.GetRun(ctx, r.projectID, r.sessionID, runID).Execute()
	if err != nil {
		return nil, responseError(response, err)
	}
	return r.newRun(run), nil
}

func (r *Runs) List(ctx context.Context) iter.Seq2[*Run, error] {
	return listAll(r.api.RunsApi.ListRuns(ctx, r.projectID, r.sessionID), r.newRun)
}

// Cancel asks the run to stop. Use Wait to know when it has.
func (r *Run) Cancel(ctx context.Context) (*Run, error) {
	run, response, err := r.runs.api.RunsApi.CancelRun(ctx, r.runs.projectID, r.SessionID, r.ID).Execute()
	if err != nil {
		return nil, responseError(response, err)
	}
	return r.runs.newRun(run), nil
}

// Wait returns the ended run and leaves r unchanged. A failed or cancelled run is not an error.
// Use ctx to limit the wait.
func (r *Run) Wait(ctx context.Context) (*Run, error) {
	for {
		run, err := r.runs.Get(ctx, r.ID)
		if err != nil || run.Ended() {
			return run, err
		}
		if err := pause(ctx, runPollInterval); err != nil {
			return nil, err
		}
	}
}

// Ended reports whether the server has finished with the run. A run can be Cancelled or Failed shortly before that.
func (r *Run) Ended() bool {
	return r.CompletedAt != nil
}

// Decode stores the run's result in target. It returns an error when the run has no result.
func (r *Run) Decode(target any) error {
	if r.Result == nil {
		return fmt.Errorf("run %s has no result (phase %s)", r.ID, r.Phase)
	}
	if err := json.Unmarshal(r.Result, target); err != nil {
		return fmt.Errorf("decode result of run %s: %w", r.ID, err)
	}
	return nil
}

func (r *Runs) create(ctx context.Context, request api.CreateRunRequest, idempotencyKey string) (*Run, error) {
	if idempotencyKey == "" {
		idempotencyKey = rand.Text()
	}

	run, response, err := r.api.RunsApi.CreateRun(ctx, r.projectID, r.sessionID).
		IdempotencyKey(idempotencyKey).
		CreateRunRequest(request).
		Execute()
	if err != nil {
		return nil, responseError(response, err)
	}
	return r.newRun(run), nil
}

func (r *Runs) newRun(run *api.Run) *Run {
	result := &Run{
		ID:                 run.Id,
		SessionID:          run.SessionId,
		Phase:              RunPhase(run.Status.Phase),
		Artifacts:          r.newArtifacts(run.Status.Artifacts),
		CreatedAt:          run.CreatedAt,
		ExecutionStartedAt: run.Status.ExecutionStartedAt,
		CompletedAt:        run.Status.CompletedAt,
		runs:               r,
	}
	if failure := run.Status.Failure; failure != nil {
		result.Failure = &RunFailure{Code: failure.Code, Message: failure.Message}
	}
	if usage := run.Usage; usage != nil {
		result.Usage = &RunUsage{
			State:        RunUsageState(usage.State),
			InputTokens:  usage.InputTokens,
			OutputTokens: usage.OutputTokens,
			CostUSD:      usage.GetCostUsd(),
		}
	}

	submission := run.Status.Submission
	if result.Phase != RunCompleted || submission == nil {
		return result
	}
	switch {
	case submission.RunResultSubmission != nil:
		result.Result = submission.RunResultSubmission.Result.Value
	case submission.RunNeedsInputSubmission != nil:
		result.NeedsInput = newRunNeedsInput(submission.RunNeedsInputSubmission.NeedsInput)
	case submission.RunUnableToCompleteSubmission != nil:
		result.Unable = &RunUnable{Reason: submission.RunUnableToCompleteSubmission.UnableToComplete.Reason}
	}
	return result
}

func newRunNeedsInput(needsInput api.RunNeedsInput) *RunNeedsInput {
	questions := make([]RunQuestion, 0, len(needsInput.Questions))
	for _, question := range needsInput.Questions {
		questions = append(questions, RunQuestion{ID: question.Id, Prompt: question.Prompt})
	}
	return &RunNeedsInput{Questions: questions}
}
