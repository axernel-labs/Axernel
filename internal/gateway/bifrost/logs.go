package bifrost

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

const (
	logsPath     = "/api/logs"
	logsPageSize = 1000

	LogStatusProcessing = "processing"
	LogStatusSuccess    = "success"
	LogStatusError      = "error"
)

type LogResponse struct {
	ID         string         `json:"id"`
	Status     string         `json:"status"`
	Cost       *float64       `json:"cost"`
	TokenUsage *LogTokenUsage `json:"token_usage"`
}

type LogTokenUsage struct {
	PromptTokens            int64                       `json:"prompt_tokens"`
	PromptTokensDetails     *LogPromptTokensDetails     `json:"prompt_tokens_details"`
	CompletionTokens        int64                       `json:"completion_tokens"`
	CompletionTokensDetails *LogCompletionTokensDetails `json:"completion_tokens_details"`
}

type LogPromptTokensDetails struct {
	CachedReadTokens  int64 `json:"cached_read_tokens"`
	CachedWriteTokens int64 `json:"cached_write_tokens"`
}

type LogCompletionTokensDetails struct {
	ReasoningTokens int64 `json:"reasoning_tokens"`
}

type listLogsEnvelope struct {
	Logs       []LogResponse  `json:"logs"`
	Pagination logsPagination `json:"pagination"`
}

type logsPagination struct {
	TotalCount int `json:"total_count"`
}

func (c *Client) ListVirtualKeyLogs(ctx context.Context, virtualKeyID string) ([]LogResponse, error) {
	var logs []LogResponse

	for {
		page, err := c.listVirtualKeyLogsPage(ctx, virtualKeyID, len(logs))
		if err != nil {
			return nil, err
		}

		logs = append(logs, page.Logs...)
		if len(page.Logs) == 0 || len(logs) >= page.Pagination.TotalCount {
			return logs, nil
		}
	}
}

func (c *Client) listVirtualKeyLogsPage(
	ctx context.Context,
	virtualKeyID string,
	offset int,
) (listLogsEnvelope, error) {
	query := url.Values{}
	query.Set("virtual_key_ids", virtualKeyID)
	query.Set("limit", strconv.Itoa(logsPageSize))
	query.Set("offset", strconv.Itoa(offset))
	query.Set("sort_by", "timestamp")
	query.Set("order", "asc")

	var response listLogsEnvelope
	err := c.requestJSON(ctx, http.MethodGet, logsPath+"?"+query.Encode(), nil, &response)
	return response, err
}
