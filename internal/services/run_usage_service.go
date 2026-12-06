package services

import (
	"context"
	"fmt"
	"time"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/gateway/bifrost"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/internal/worker/runusage"
	"github.com/Stackdome/Axernel-Strands/pkg/worker"
)

type RunUsageService interface {
	InternalRecordRunUsage(ctx context.Context, runID string) (done bool, err error)
	InternalRequestRunUsageRecording(ctx context.Context, runID string) error
}

type RunUsageEnqueuer interface {
	Enqueue(operand worker.Operand) error
}

type RunUsageGateway interface {
	ListVirtualKeyLogs(ctx context.Context, virtualKeyID string) ([]bifrost.LogResponse, error)
}

type RunUsageServiceSpec struct {
	RunUsageStore stores.RunUsageStore
	Gateway       RunUsageGateway
	Enqueuer      RunUsageEnqueuer
}

type runUsageService struct {
	runUsageStore stores.RunUsageStore
	gateway       RunUsageGateway
	enqueuer      RunUsageEnqueuer
}

func NewRunUsageService(spec RunUsageServiceSpec) RunUsageService {
	return &runUsageService{
		runUsageStore: spec.RunUsageStore,
		gateway:       spec.Gateway,
		enqueuer:      spec.Enqueuer,
	}
}

func (s *runUsageService) InternalRequestRunUsageRecording(ctx context.Context, runID string) error {
	return s.enqueuer.Enqueue(runusage.RunUsageOperand{ID: runID})
}

func (s *runUsageService) InternalRecordRunUsage(ctx context.Context, runID string) (done bool, err error) {
	usage, err := s.runUsageStore.Get(ctx, runID)
	switch {
	case apperrors.IsNotFound(err):
		return true, nil
	case err != nil:
		return false, err
	}
	if usage.State != models.RunUsageStatePending {
		return true, nil
	}
	if usage.GatewayVirtualKeyID == nil {
		return false, fmt.Errorf("pending run usage %s has no gateway virtual key", runID)
	}

	logs, err := s.gateway.ListVirtualKeyLogs(ctx, *usage.GatewayVirtualKeyID)
	if err != nil {
		return false, fmt.Errorf("list gateway logs for run %s: %w", runID, err)
	}
	if hasProcessingLog(logs) {
		return false, nil
	}

	if err := s.runUsageStore.Record(ctx, runID, measureRunUsage(logs), time.Now().UTC()); err != nil {
		return false, err
	}
	return true, nil
}

func hasProcessingLog(logs []bifrost.LogResponse) bool {
	for _, log := range logs {
		if log.Status == bifrost.LogStatusProcessing {
			return true
		}
	}
	return false
}

func measureRunUsage(logs []bifrost.LogResponse) models.RunUsageMeasurement {
	var measurement models.RunUsageMeasurement
	var cost float64
	costKnown := true

	for _, log := range logs {
		measurement.Requests++
		if log.Status == bifrost.LogStatusError {
			measurement.FailedRequests++
		}
		addTokenUsage(&measurement, log.TokenUsage)

		switch {
		case log.Cost != nil:
			cost += *log.Cost
		case log.Status == bifrost.LogStatusSuccess:
			costKnown = false
		}
	}

	if costKnown {
		measurement.CostUSD = &cost
	}
	return measurement
}

func addTokenUsage(measurement *models.RunUsageMeasurement, usage *bifrost.LogTokenUsage) {
	if usage == nil {
		return
	}
	measurement.InputTokens += usage.PromptTokens
	measurement.OutputTokens += usage.CompletionTokens
	if details := usage.PromptTokensDetails; details != nil {
		measurement.CacheReadInputTokens += details.CachedReadTokens
		measurement.CacheWriteInputTokens += details.CachedWriteTokens
	}
	if details := usage.CompletionTokensDetails; details != nil {
		measurement.ReasoningOutputTokens += details.ReasoningTokens
	}
}
