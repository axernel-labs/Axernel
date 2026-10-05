package sdk

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"

	api "github.com/Stackdome/Axernel-Strands/apis/supervisor"
)

// StreamEvents opens UI events after the given supervisor sequence. Zero starts at the beginning.
func (c *Client) StreamEvents(ctx context.Context, runID string, after int64) (*Stream[api.RunEvent], error) {
	body, err := c.openStream(ctx, runID, "events", after)
	if err != nil {
		return nil, err
	}
	return newStream[api.RunEvent](body), nil
}

// StreamAudit opens tool audit records after the given supervisor sequence.
func (c *Client) StreamAudit(ctx context.Context, runID string, after int64) (*Stream[api.AuditRecord], error) {
	body, err := c.openStream(ctx, runID, "audit", after)
	if err != nil {
		return nil, err
	}
	return newStream[api.AuditRecord](body), nil
}

func (c *Client) openStream(ctx context.Context, runID, name string, after int64) (io.ReadCloser, error) {
	configuration := c.API.GetConfig()
	endpoint := configuration.Servers[0].URL + "/internal/v1/runs/" + url.PathEscape(runID) + "/" + name
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	for name, value := range configuration.DefaultHeader {
		request.Header.Set(name, value)
	}
	request.Header.Set("Accept", "text/event-stream")
	request.Header.Set("Last-Event-ID", strconv.FormatInt(after, 10))
	response, err := configuration.HTTPClient.Do(request)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		defer response.Body.Close()
		var failure api.APIError
		if err := json.NewDecoder(response.Body).Decode(&failure); err != nil {
			return nil, fmt.Errorf("decode HTTP %d stream error: %w", response.StatusCode, err)
		}
		return nil, &Error{StatusCode: response.StatusCode, Response: failure}
	}
	return response.Body, nil
}

// Error carries the generated API error from HTTP or stream.error responses.
// StatusCode is zero for errors received inside an established stream.
type Error struct {
	StatusCode int
	Response   api.APIError
}

func (e *Error) Error() string {
	return e.Response.Code + ": " + e.Response.Message
}
