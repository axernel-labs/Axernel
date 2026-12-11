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

func PresentProjectUsage(report models.ProjectUsage) api.ProjectUsage {
	result := api.ProjectUsage{
		Totals:   presentProjectUsageTotals(report.Totals),
		ByDay:    make([]api.ProjectUsageDay, 0, len(report.ByDay)),
		ByAgent:  make([]api.ProjectUsageAgent, 0, len(report.ByAgent)),
		Sessions: make([]api.ProjectUsageSession, 0, len(report.Sessions)),
	}
	for _, day := range report.ByDay {
		result.ByDay = append(result.ByDay, presentProjectUsageDay(day))
	}
	for _, agent := range report.ByAgent {
		result.ByAgent = append(result.ByAgent, presentProjectUsageAgent(agent))
	}
	for _, session := range report.Sessions {
		result.Sessions = append(result.Sessions, presentProjectUsageSession(session))
	}
	return result
}

func presentProjectUsageTotals(row models.ProjectUsageTotals) api.ProjectUsageTotals {
	cost := "0"
	if formatted := presentCostUSD(row.Measurement.CostUSD); formatted != nil {
		cost = *formatted
	}
	return api.ProjectUsageTotals{
		Sessions:              row.Sessions,
		RecordedRuns:          row.RecordedRuns,
		PendingRuns:           row.PendingRuns,
		UnavailableRuns:       row.UnavailableRuns,
		UnpricedRuns:          row.UnpricedRuns,
		InputTokens:           row.Measurement.InputTokens,
		CacheReadInputTokens:  row.Measurement.CacheReadInputTokens,
		CacheWriteInputTokens: row.Measurement.CacheWriteInputTokens,
		OutputTokens:          row.Measurement.OutputTokens,
		ReasoningOutputTokens: row.Measurement.ReasoningOutputTokens,
		Requests:              row.Measurement.Requests,
		FailedRequests:        row.Measurement.FailedRequests,
		CostUsd:               cost,
	}
}

func presentProjectUsageDay(row models.ProjectUsageDay) api.ProjectUsageDay {
	return api.ProjectUsageDay{Day: row.Day, Usage: presentProjectUsageTotals(row.ProjectUsageTotals)}
}

func presentProjectUsageAgent(row models.ProjectUsageAgent) api.ProjectUsageAgent {
	return api.ProjectUsageAgent{AgentId: row.AgentID, Usage: presentProjectUsageTotals(row.ProjectUsageTotals)}
}

func presentProjectUsageSession(row models.ProjectUsageSession) api.ProjectUsageSession {
	return api.ProjectUsageSession{
		SessionId: row.SessionID,
		Name:      row.Name,
		AgentId:   row.AgentID,
		CreatedAt: row.CreatedAt,
		Usage:     presentProjectUsageTotals(row.ProjectUsageTotals),
	}
}
