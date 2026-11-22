package handlers

import (
	"context"
	"io"
	"net/http"

	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/services"
	"github.com/Stackdome/Axernel-Strands/pkg/logger"
	"github.com/Stackdome/Axernel-Strands/pkg/sse"
	"github.com/gorilla/mux"
)

type RunStreamHandlerSpec struct {
	RunStreamService services.RunStreamService
	Logger           logger.Logger
}

type runStreamHandler struct {
	streams services.RunStreamService
	logger  logger.Logger
}

func NewRunStreamHandler(spec RunStreamHandlerSpec) *runStreamHandler {
	return &runStreamHandler{
		streams: spec.RunStreamService,
		logger:  spec.Logger,
	}
}

func (h *runStreamHandler) Events(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := mux.Vars(r)

	stream, err := h.streams.OpenEvents(
		ctx,
		params["projectId"],
		params["sessionId"],
		params["runId"],
		r.Header.Get("Last-Event-ID"),
	)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	defer h.closeStream(ctx, stream)

	writer, err := sse.Open(w)
	if err != nil {
		if writer == nil {
			WriteError(ctx, w, h.logger, apperrors.StreamUnavailable(err))
		} else {
			h.logger.Error(ctx, "open event response: %v", err)
		}
		return
	}

	for event, err := range stream.Events() {
		if err != nil {
			h.writeStreamFailure(ctx, writer, err)
			return
		}

		if err := writer.Write(stream.Cursor(event.Sequence), event.Type, event); err != nil {
			h.logStreamWriteFailure(ctx, err)
			return
		}
	}

	h.writeStreamEnd(ctx, writer)
}

func (h *runStreamHandler) Audit(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := mux.Vars(r)

	stream, err := h.streams.OpenAudit(
		ctx,
		params["projectId"],
		params["sessionId"],
		params["runId"],
		r.Header.Get("Last-Event-ID"),
	)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	defer h.closeStream(ctx, stream)

	writer, err := sse.Open(w)
	if err != nil {
		if writer == nil {
			WriteError(ctx, w, h.logger, apperrors.StreamUnavailable(err))
		} else {
			h.logger.Error(ctx, "open audit response: %v", err)
		}
		return
	}

	for record, err := range stream.Events() {
		if err != nil {
			h.writeStreamFailure(ctx, writer, err)
			return
		}

		if err := writer.Write(stream.Cursor(record.Sequence), record.Type, record); err != nil {
			h.logStreamWriteFailure(ctx, err)
			return
		}
	}

	h.writeStreamEnd(ctx, writer)
}

func (h *runStreamHandler) closeStream(ctx context.Context, stream io.Closer) {
	if err := stream.Close(); err != nil {
		h.logger.Error(ctx, "close upstream run stream: %v", err)
	}
}

func (h *runStreamHandler) writeStreamFailure(ctx context.Context, writer *sse.Writer, cause error) {
	if ctx.Err() != nil {
		return
	}

	h.logger.Error(ctx, "read upstream run stream: %v", cause)

	failure := apperrors.StreamUnavailable(cause)
	response := api.APIError{
		Code:    string(failure.Code),
		Message: failure.Message,
	}
	if err := writer.Write("", sse.ErrorEvent, response); err != nil {
		h.logStreamWriteFailure(ctx, err)
	}
}

func (h *runStreamHandler) writeStreamEnd(ctx context.Context, writer *sse.Writer) {
	if ctx.Err() != nil {
		return
	}

	if err := writer.Write("", sse.EndEvent, struct{}{}); err != nil {
		h.logStreamWriteFailure(ctx, err)
	}
}

func (h *runStreamHandler) logStreamWriteFailure(ctx context.Context, err error) {
	if ctx.Err() == nil {
		h.logger.Debug(ctx, "write run stream response: %v", err)
	}
}
