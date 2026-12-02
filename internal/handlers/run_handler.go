package handlers

import (
	"net/http"

	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/converters"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/presenters"
	"github.com/Stackdome/Axernel-Strands/internal/services"
	"github.com/Stackdome/Axernel-Strands/pkg/logger"
	"github.com/gorilla/mux"
	"k8s.io/apimachinery/pkg/api/meta"
)

const idempotencyKeyHeader = "Idempotency-Key"

type RunHandlerSpec struct {
	RunService services.RunService
	Logger     logger.Logger
}

type runHandler struct {
	runService services.RunService
	logger     logger.Logger
}

func NewRunHandler(spec RunHandlerSpec) *runHandler {
	return &runHandler{
		runService: spec.RunService,
		logger:     spec.Logger,
	}
}

func (h *runHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := mux.Vars(r)

	var request api.CreateRunRequest
	if err := decodeRequest(r, &request); err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	input := converters.ConvertCreateRunRequest(request, r.Header.Get(idempotencyKeyHeader))
	run, created, err := h.runService.Create(ctx, params["projectId"], params["sessionId"], input)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}

	response := presenters.PresentRun(*run, nil)
	if err := writeJSON(w, status, response); err != nil {
		h.logger.Error(ctx, "write run response: %v", err)
	}
}

func (h *runHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := mux.Vars(r)

	run, err := h.runService.GetWithUsage(
		ctx,
		params["projectId"],
		params["sessionId"],
		params["runId"],
	)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	response := presenters.PresentRun(run.Run, run.Usage)
	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write run response: %v", err)
	}
}

func (h *runHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	routeParams := mux.Vars(r)
	params, err := parseListParams(r)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	runs, err := h.runService.ListWithUsage(ctx, routeParams["projectId"], routeParams["sessionId"], params)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}
	response := presenters.PresentRunList(runs)
	if err := writeJSON(w, http.StatusOK, response); err != nil {
		h.logger.Error(ctx, "write run list response: %v", err)
	}
}

func (h *runHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := mux.Vars(r)

	accepted, run, err := h.runService.RequestCancellation(
		ctx,
		params["projectId"],
		params["sessionId"],
		params["runId"],
	)
	if err != nil {
		WriteError(ctx, w, h.logger, err)
		return
	}

	status := http.StatusOK
	if accepted && !meta.IsStatusConditionTrue(run.Status.Conditions, models.RunCompletedCondition) {
		status = http.StatusAccepted
	}

	response := presenters.PresentRun(*run, nil)
	if err := writeJSON(w, status, response); err != nil {
		h.logger.Error(ctx, "write run cancellation response: %v", err)
	}
}
