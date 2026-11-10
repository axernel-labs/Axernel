package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	api "github.com/Stackdome/Axernel-Strands/apis/supervisor"
	"github.com/Stackdome/Axernel-Strands/pkg/sse"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/presenters"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/services"
)

type RunStreamHandlerSpec struct {
	Runs    services.RunService
	Streams services.RunStreamService
}

type RunStreamHandler struct {
	runs    services.RunService
	streams services.RunStreamService
}

func NewRunStreamHandler(spec RunStreamHandlerSpec) *RunStreamHandler {
	return &RunStreamHandler{runs: spec.Runs, streams: spec.Streams}
}

func (h *RunStreamHandler) Events(w http.ResponseWriter, r *http.Request) {
	after, err := streamCursor(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	if _, err := h.runs.Get(r.Context(), r.PathValue("runId")); err != nil {
		writeRunError(w, err)
		return
	}

	writer, err := sse.Open(w)
	if err != nil {
		if writer == nil {
			writeError(w, http.StatusServiceUnavailable, "unavailable", "Streaming is unavailable.")
		}
		return
	}

	for record, err := range h.streams.StreamEvents(r.Context(), r.PathValue("runId"), after) {
		if err != nil {
			h.writeStreamFailure(r, writer)
			return
		}

		event, err := presenters.PresentRunEvent(record)
		if err != nil {
			h.writeStreamFailure(r, writer)
			return
		}
		if err := writer.Write(strconv.FormatInt(record.Cursor, 10), event.Type, event); err != nil {
			return
		}
	}
	if r.Context().Err() != nil {
		return
	}

	h.finish(r, writer, models.RunFailureEventCapture)
}

func (h *RunStreamHandler) Audit(w http.ResponseWriter, r *http.Request) {
	after, err := streamCursor(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	if _, err := h.runs.Get(r.Context(), r.PathValue("runId")); err != nil {
		writeRunError(w, err)
		return
	}

	writer, err := sse.Open(w)
	if err != nil {
		if writer == nil {
			writeError(w, http.StatusServiceUnavailable, "unavailable", "Streaming is unavailable.")
		}
		return
	}

	for record, err := range h.streams.StreamAudit(r.Context(), r.PathValue("runId"), after) {
		if err != nil {
			h.writeStreamFailure(r, writer)
			return
		}

		audit, err := presenters.PresentAuditRecord(record)
		if err != nil {
			h.writeStreamFailure(r, writer)
			return
		}
		if err := writer.Write(strconv.FormatInt(record.Cursor, 10), audit.Type, audit); err != nil {
			return
		}
	}
	if r.Context().Err() != nil {
		return
	}

	h.finish(r, writer, models.RunFailureAuditCapture)
}

func (h *RunStreamHandler) writeStreamFailure(r *http.Request, writer *sse.Writer) {
	if r.Context().Err() != nil {
		return
	}
	_ = writer.Write("", sse.ErrorEvent, api.APIError{Code: "unavailable", Message: "Stream could not be read."})
}

func (h *RunStreamHandler) finish(r *http.Request, writer *sse.Writer, captureFailure models.RunFailureCode) {
	run, err := h.runs.Get(r.Context(), r.PathValue("runId"))
	if err != nil {
		_ = writer.Write("", sse.ErrorEvent, api.APIError{Code: "unavailable", Message: "Run status could not be read."})
		return
	}
	if run.Status.IsConditionTrue(models.RunFailedCondition) && run.Status.Failure != nil &&
		run.Status.Failure.Code == captureFailure {
		_ = writer.Write(
			"",
			sse.ErrorEvent,
			api.APIError{
				Code:    strings.ToLower(string(captureFailure)),
				Message: "Stream capture failed; records may be incomplete.",
			},
		)
		return
	}
	_ = writer.Write("", sse.EndEvent, struct{}{})
}

func streamCursor(r *http.Request) (int64, error) {
	value := r.Header.Get("Last-Event-ID")
	if value == "" {
		value = r.URL.Query().Get("after")
	}
	if value == "" {
		return 0, nil
	}
	cursor, err := strconv.ParseInt(value, 10, 64)
	if err != nil || cursor < 0 {
		return 0, fmt.Errorf("stream cursor must be a nonnegative integer")
	}
	return cursor, nil
}
