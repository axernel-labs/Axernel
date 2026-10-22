package handlers

import (
	"net/http"
	"strings"

	api "github.com/Stackdome/Axernel-Strands/apis/supervisor"
	"github.com/Stackdome/Axernel-Strands/pkg/stream"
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
	h.serve(w, r, models.RunFailureEventCapture, func(after int64, writer *sseWriter) error {
		return h.streams.StreamEvents(
			r.Context(),
			r.PathValue("runId"),
			after,
			func(record stream.Record[models.RunnerEventRecord]) error {
				event, err := presenters.PresentRunEvent(record)
				if err != nil {
					return err
				}
				return writer.write(record.Cursor, event.Type, event)
			},
		)
	})
}

func (h *RunStreamHandler) Audit(w http.ResponseWriter, r *http.Request) {
	h.serve(w, r, models.RunFailureAuditCapture, func(after int64, writer *sseWriter) error {
		return h.streams.StreamAudit(
			r.Context(),
			r.PathValue("runId"),
			after,
			func(record stream.Record[models.RunnerAuditRecord]) error {
				audit, err := presenters.PresentAuditRecord(record)
				if err != nil {
					return err
				}
				return writer.write(record.Cursor, audit.Type, audit)
			},
		)
	})
}

func (h *RunStreamHandler) serve(
	w http.ResponseWriter,
	r *http.Request,
	captureFailure models.RunFailureCode,
	send func(int64, *sseWriter) error,
) {
	after, err := streamCursor(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	if _, err := h.runs.Get(r.Context(), r.PathValue("runId")); err != nil {
		writeRunError(w, err)
		return
	}
	writer, err := openSSE(w)
	if err != nil {
		if writer == nil {
			writeError(w, http.StatusServiceUnavailable, "unavailable", "Streaming is unavailable.")
		}
		return
	}

	err = send(after, writer)
	if r.Context().Err() != nil {
		return
	}
	if err != nil {
		_ = writer.write(0, streamError, api.APIError{Code: "unavailable", Message: "Stream could not be read."})
		return
	}
	h.finish(r, writer, captureFailure)
}

func (h *RunStreamHandler) finish(r *http.Request, writer *sseWriter, captureFailure models.RunFailureCode) {
	run, err := h.runs.Get(r.Context(), r.PathValue("runId"))
	if err != nil {
		_ = writer.write(0, streamError, api.APIError{Code: "unavailable", Message: "Run status could not be read."})
		return
	}
	if run.Status.IsConditionTrue(models.RunFailedCondition) && run.Status.Failure != nil &&
		run.Status.Failure.Code == captureFailure {
		_ = writer.write(
			0,
			streamError,
			api.APIError{
				Code:    strings.ToLower(string(captureFailure)),
				Message: "Stream capture failed; records may be incomplete.",
			},
		)
		return
	}
	_ = writer.write(0, streamEnd, struct{}{})
}
