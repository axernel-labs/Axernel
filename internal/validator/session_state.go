package validator

import (
	"fmt"
	"slices"
	"strings"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/samber/lo"
)

var sessionStates = []models.SessionState{
	models.SessionStateIdle,
	models.SessionStateRunning,
	models.SessionStateRequiresAction,
	models.SessionStateClosed,
}

func ParseSessionStateSelector(selector string) ([]models.SessionState, error) {
	if selector == "" {
		return nil, nil
	}

	states := make([]models.SessionState, 0)
	for _, value := range strings.Split(selector, ",") {
		state := models.SessionState(value)
		if !slices.Contains(sessionStates, state) {
			return nil, apperrors.InvalidRequest(fmt.Sprintf("Unknown session state %q.", value))
		}
		states = append(states, state)
	}
	return lo.Uniq(states), nil
}
