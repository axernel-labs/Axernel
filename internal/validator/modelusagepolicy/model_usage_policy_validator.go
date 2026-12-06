package modelusagepolicy

import (
	"math"
	"strings"
	"time"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/validator"
)

type modelUsagePolicyValidator struct{}

func NewModelUsagePolicyValidator() validator.ModelUsagePolicyValidator {
	return modelUsagePolicyValidator{}
}

func (modelUsagePolicyValidator) Validate(policy models.ModelUsagePolicy) error {
	switch {
	case strings.TrimSpace(policy.OrgID) == "":
		return apperrors.InvalidRequest("Organisation ID is required.")
	case math.IsNaN(policy.MaxLimitUSD), math.IsInf(policy.MaxLimitUSD, 0), policy.MaxLimitUSD < 0:
		return apperrors.InvalidRequest("Model usage limit must be a finite, nonnegative USD amount.")
	case !validResetDuration(policy.ResetDuration):
		return apperrors.InvalidRequest("Model usage reset duration must be a valid positive duration.")
	default:
		return nil
	}
}

func validResetDuration(value string) bool {
	if value == "" {
		return false
	}

	multiplier := time.Duration(1)
	switch value[len(value)-1] {
	case 'd':
		multiplier = 24
	case 'w':
		multiplier = 24 * 7
	case 'M':
		multiplier = 24 * 30
	case 'Q':
		multiplier = 24 * 90
	case 'Y':
		multiplier = 24 * 365
	}
	if multiplier != 1 {
		value = value[:len(value)-1] + "h"
	}

	duration, err := time.ParseDuration(value)
	return err == nil && duration > 0 && duration <= time.Duration(math.MaxInt64)/multiplier
}
