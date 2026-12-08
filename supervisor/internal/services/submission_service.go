package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/artifacts"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/stores"
)

const MaxSubmissionAttempts = 20

var (
	ErrRunCompleted       = errors.New("run processing is complete")
	ErrRunAttemptMismatch = errors.New("submission does not belong to the current run attempt")
)

type SubmissionService interface {
	Get(ctx context.Context, runID string) (run models.Run, submission *models.AcceptedSubmission, err error)
	Submit(ctx context.Context, runID string, runAttempt int, candidate models.SubmissionCandidate) (
		submission *models.AcceptedSubmission,
		attempt int,
		problems []string,
		err error,
	)
}

type SubmissionServiceSpec struct {
	Runs        stores.RunStore
	Submissions stores.RunSubmissionStore
	Artifacts   artifacts.ArtifactVerifier
}

type submissionService struct {
	runStore         stores.RunStore
	submissionStore  stores.RunSubmissionStore
	artifactVerifier artifacts.ArtifactVerifier
}

func NewSubmissionService(spec SubmissionServiceSpec) SubmissionService {
	return &submissionService{
		runStore:         spec.Runs,
		submissionStore:  spec.Submissions,
		artifactVerifier: spec.Artifacts,
	}
}

func (s *submissionService) Get(ctx context.Context, runID string) (models.Run, *models.AcceptedSubmission, error) {
	run, err := s.runStore.Get(ctx, runID)
	if err != nil {
		return models.Run{}, nil, fmt.Errorf("load run %s for submission state: %w", runID, err)
	}
	saved, err := s.submissionStore.Get(ctx, runID, run.Status.RunAttempt)
	if err != nil {
		return models.Run{}, nil, fmt.Errorf("read accepted submission for run %s: %w", runID, err)
	}
	if saved == nil {
		return run, nil, nil
	}
	return run, &saved.Submission, nil
}

func (s *submissionService) Submit(ctx context.Context, runID string, runAttempt int, candidate models.SubmissionCandidate) (
	submission *models.AcceptedSubmission,
	submissionAttempt int,
	problems []string,
	err error,
) {
	run, err := s.runStore.Get(ctx, runID)
	if err != nil {
		return nil, 0, nil, fmt.Errorf("load run %s for submission: %w", runID, err)
	}
	submissionAttempt = run.Status.SubmissionAttempts
	if run.Status.RunAttempt != runAttempt {
		return nil, submissionAttempt, nil, ErrRunAttemptMismatch
	}

	existing, err := s.submissionStore.Get(ctx, runID, runAttempt)
	if err != nil {
		return nil, submissionAttempt, nil, fmt.Errorf("read accepted submission for run %s: %w", runID, err)
	}
	switch {
	case existing != nil:
		// Repeated requests return the original accepted outcome.
		return &existing.Submission, submissionAttempt, nil, nil
	case run.Status.IsConditionTrue(models.RunCompletedCondition):
		return nil, submissionAttempt, nil, ErrRunCompleted
	case submissionAttempt >= MaxSubmissionAttempts:
		return nil, submissionAttempt, []string{"Submission attempt limit reached."}, nil
	}

	// A bad configured schema is a supervisor error, not an agent mistake.
	validator, err := NewSubmissionValidator(run.Spec.Agent.OutputSchema, s.artifactVerifier)
	if err != nil {
		return nil, submissionAttempt, nil, fmt.Errorf("prepare submission validation for run %s: %w", runID, err)
	}
	if err := s.runStore.IncrementSubmissionAttempts(ctx, runID); err != nil {
		return nil, submissionAttempt, nil, fmt.Errorf("count submission for run %s: %w", runID, err)
	}
	submissionAttempt++
	verified, problems, err := validator.Validate(runID, candidate, run.Spec.Artifacts)
	if err != nil {
		return nil, submissionAttempt, nil, fmt.Errorf("validate submission for run %s: %w", runID, err)
	}
	if len(problems) > 0 {
		return nil, submissionAttempt, problems, nil
	}

	var accepted models.AcceptedSubmission
	switch {
	case candidate.Result != nil:
		accepted.Result = &models.AcceptedResult{
			Value: candidate.Result.Value, VerifiedArtifacts: verified,
		}
	case candidate.NeedsInput != nil:
		accepted.NeedsInput = candidate.NeedsInput
	case candidate.UnableToComplete != nil:
		accepted.UnableToComplete = candidate.UnableToComplete
	}

	saved, err := s.submissionStore.Create(ctx, models.RunSubmission{
		RunID: runID, RunAttempt: runAttempt, Submission: accepted,
	})
	if err != nil {
		return nil, submissionAttempt, nil, fmt.Errorf("save accepted submission for run %s: %w", runID, err)
	}
	return &saved.Submission, submissionAttempt, nil, nil
}
