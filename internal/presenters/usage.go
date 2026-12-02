package presenters

import (
	"math"
	"strconv"

	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/models"
)

func PresentSessionUsage(usage models.SessionUsage) api.SessionUsage {
	return api.SessionUsage{
		RecordedRuns:          usage.RecordedRuns,
		PendingRuns:           usage.PendingRuns,
		UnavailableRuns:       usage.UnavailableRuns,
		InputTokens:           usage.Measurement.InputTokens,
		CacheReadInputTokens:  usage.Measurement.CacheReadInputTokens,
		CacheWriteInputTokens: usage.Measurement.CacheWriteInputTokens,
		OutputTokens:          usage.Measurement.OutputTokens,
		ReasoningOutputTokens: usage.Measurement.ReasoningOutputTokens,
		Requests:              usage.Measurement.Requests,
		FailedRequests:        usage.Measurement.FailedRequests,
		CostUsd:               presentCostUSD(usage.Measurement.CostUSD),
	}
}

func presentRunUsage(usage *models.RunUsage) *api.RunUsage {
	if usage == nil {
		return nil
	}
	return &api.RunUsage{
		State:                 string(usage.State),
		UnavailableReason:     (*string)(usage.UnavailableReason),
		InputTokens:           usage.Measurement.InputTokens,
		CacheReadInputTokens:  usage.Measurement.CacheReadInputTokens,
		CacheWriteInputTokens: usage.Measurement.CacheWriteInputTokens,
		OutputTokens:          usage.Measurement.OutputTokens,
		ReasoningOutputTokens: usage.Measurement.ReasoningOutputTokens,
		Requests:              usage.Measurement.Requests,
		FailedRequests:        usage.Measurement.FailedRequests,
		CostUsd:               presentCostUSD(usage.Measurement.CostUSD),
		RecordedAt:            usage.RecordedAt,
	}
}

const costUSDDecimalPlaces = 10

func presentCostUSD(cost *float64) *string {
	if cost == nil {
		return nil
	}
	scale := math.Pow10(costUSDDecimalPlaces)
	presented := strconv.FormatFloat(math.Round(*cost*scale)/scale, 'f', -1, 64)
	return &presented
}
