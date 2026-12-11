package validator

import (
	"fmt"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

func ParseSessionSort(value string) (stores.SessionSort, error) {
	switch sort := stores.SessionSort(value); sort {
	case "":
		return stores.SessionSortOldest, nil
	case stores.SessionSortOldest, stores.SessionSortNewest:
		return sort, nil
	default:
		return "", apperrors.InvalidRequest(fmt.Sprintf("Unknown session sort %q.", value))
	}
}
