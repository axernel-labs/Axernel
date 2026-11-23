package pgstore

import (
	"context"
	"errors"
	"fmt"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

const postgresInvalidTextRepresentation = "22P02"

func translateDatabaseError(operation string, err error) error {
	cause := fmt.Errorf("%s: %w", operation, err)
	switch {
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return cause
	case errors.Is(err, gorm.ErrRecordNotFound), isInvalidTextRepresentation(err):
		return &apperrors.Error{
			Code:    apperrors.CodeNotFound,
			Message: "Resource not found.",
			Cause:   cause,
		}
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return &apperrors.Error{
			Code:    apperrors.CodeAlreadyExists,
			Message: "Resource already exists.",
			Cause:   cause,
		}
	case errors.Is(err, gorm.ErrForeignKeyViolated):
		return &apperrors.Error{
			Code:    apperrors.CodeReferencedResourceMissing,
			Message: "Referenced resource does not exist.",
			Cause:   cause,
		}
	default:
		return &apperrors.Error{
			Code:    apperrors.CodeInternal,
			Message: "An internal error occurred while interacting with the database",
			Cause:   cause,
		}
	}
}

func isInvalidTextRepresentation(err error) bool {
	var postgresError *pgconn.PgError
	return errors.As(err, &postgresError) && postgresError.Code == postgresInvalidTextRepresentation
}
