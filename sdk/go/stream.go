package axernel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"iter"
	"net/http"
	"net/url"
	"time"

	"github.com/axernel-labs/axernel/sdk/go/api"
	gosse "github.com/tmaxmax/go-sse"
)

const (
	maxStreamMessageBytes = 2 << 20
	reconnectDelay        = time.Second
	codeStreamNotReady    = "stream_not_ready"
	eventStreamMediaType  = "text/event-stream"
	streamEndEvent        = "stream.end"
	streamErrorEvent      = "stream.error"
)

var errInvalidStreamError = errors.New("invalid stream.error payload")

// runStream reads one of a run's streams to its end, reconnecting when the connection is lost.
type runStream struct {
	run           *Run
	name          string
	lastMessageID string
	finalRun      *Run
}

func followStream[Generated, Item any](
	ctx context.Context, run *Run, name string, convert func(*Generated) *Item,
) iter.Seq2[*Item, error] {
	return func(yield func(*Item, error) bool) {
		stream := &runStream{run: run, name: name}
		for message, err := range stream.messages(ctx) {
			if err != nil {
				yield(nil, err)
				return
			}

			var record Generated
			if err := json.Unmarshal([]byte(message.Data), &record); err != nil {
				yield(nil, fmt.Errorf("decode %s: %w", message.Type, err))
				return
			}
			if !yield(convert(&record), nil) {
				return
			}
		}
	}
}

func (s *runStream) messages(ctx context.Context) iter.Seq2[gosse.Event, error] {
	return func(yield func(gosse.Event, error) bool) {
		deliver := func(message gosse.Event) bool {
			return yield(message, nil)
		}

		for {
			err := s.readConnection(ctx, deliver)
			if err == nil {
				return
			}

			reconnect, err := s.waitToReconnect(ctx, err)
			if err != nil {
				yield(gosse.Event{}, err)
				return
			}
			if !reconnect {
				return
			}
		}
	}
}

func (s *runStream) readConnection(ctx context.Context, deliver func(gosse.Event) bool) error {
	body, err := s.open(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = body.Close() }()

	for message, err := range gosse.Read(body, &gosse.ReadConfig{MaxEventSize: maxStreamMessageBytes}) {
		if err != nil {
			return err
		}
		switch message.Type {
		case streamEndEvent:
			return nil
		case streamErrorEvent:
			return decodeStreamError(message.Data)
		}

		s.lastMessageID = message.LastEventID
		if !deliver(message) {
			return nil
		}
	}
	return io.ErrUnexpectedEOF
}

func (s *runStream) open(ctx context.Context) (io.ReadCloser, error) {
	path := "/api/v1/projects/" + url.PathEscape(s.run.runs.projectID) +
		"/sessions/" + url.PathEscape(s.run.SessionID) +
		"/runs/" + url.PathEscape(s.run.ID) + "/" + s.name
	request, err := newRequest(ctx, s.run.runs.api, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Accept", eventStreamMediaType)
	if s.lastMessageID != "" {
		request.Header.Set("Last-Event-ID", s.lastMessageID)
	}

	response, err := send(s.run.runs.api, request)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}

// waitToReconnect reports whether to connect again after a failure. Once the run has ended, it allows one more try.
func (s *runStream) waitToReconnect(ctx context.Context, failure error) (bool, error) {
	if s.finalRun != nil {
		started := s.finalRun.ExecutionStartedAt != nil ||
			s.finalRun.Phase == RunCompleted || s.lastMessageID != ""
		if !started && streamNotReady(failure) {
			return false, nil
		}
		return false, failure
	}
	if !temporaryStreamFailure(failure) {
		return false, failure
	}

	run, err := s.run.runs.Get(ctx, s.run.ID)
	if err != nil {
		return false, err
	}
	if run.Ended() {
		s.finalRun = run
	}
	return true, pause(ctx, reconnectDelay)
}

func temporaryStreamFailure(err error) bool {
	if errors.Is(err, errInvalidStreamError) {
		return false
	}

	var failure *Error
	if !errors.As(err, &failure) {
		return true
	}
	reportedInsideStream := failure.StatusCode == 0
	return reportedInsideStream || temporaryStatus(failure.StatusCode)
}

func streamNotReady(err error) bool {
	var failure *Error
	return errors.As(err, &failure) && failure.Code == codeStreamNotReady
}

func decodeStreamError(data string) error {
	var failure api.APIError
	if err := json.Unmarshal([]byte(data), &failure); err != nil {
		return fmt.Errorf("%w: %w", errInvalidStreamError, err)
	}
	return &Error{Code: failure.Code, Message: failure.Message}
}
