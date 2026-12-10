package services

import (
	"context"
	"errors"
	"net/http"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/sdk"
	. "github.com/onsi/ginkgo/v2"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

var _ = Describe("classifyStreamOpenError", func() {
	unreachable := errors.New("dial tcp: connection refused")

	runWithExecutionStarted := func(executionStarted bool) *models.Run {
		run := &models.Run{}
		if executionStarted {
			run.Status.Conditions = []metav1.Condition{{
				Type:   models.RunExecutionStartedCondition,
				Status: metav1.ConditionTrue,
				Reason: models.RunReasonExecutionStarted,
			}}
		}
		return run
	}

	DescribeTable("tells a stream that is not ready yet from one that is unavailable",
		func(executionStarted bool, cause error, expected apperrors.Code) {
			err := classifyStreamOpenError(context.Background(), runWithExecutionStarted(executionStarted), cause)

			expectRunErrorCode(err, expected)
		},
		Entry("an unreachable supervisor before execution starts is not ready",
			false, unreachable, apperrors.CodeStreamNotReady),
		Entry("an unreachable supervisor after execution started is unavailable",
			true, unreachable, apperrors.CodeStreamUnavailable),
		Entry("a run the supervisor does not know yet is not ready",
			true, &sdk.Error{StatusCode: http.StatusNotFound}, apperrors.CodeStreamNotReady),
	)
})
