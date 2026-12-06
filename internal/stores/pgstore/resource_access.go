package pgstore

import (
	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const resourceIDColumn = "id"

func applyResourceAccess(query *gorm.DB, idColumn clause.Column, access auth.ResourceAccess) *gorm.DB {
	switch {
	case access.All:
		return query
	case len(access.IDs) == 0:
		return query.Where("FALSE")
	default:
		return query.Where(clause.IN{
			Column: idColumn,
			Values: resourceIDValues(access.IDs),
		})
	}
}

func resourceIDValues(ids []string) []any {
	values := make([]any, len(ids))
	for i, id := range ids {
		values[i] = id
	}
	return values
}
