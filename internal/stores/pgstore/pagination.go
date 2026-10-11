package pgstore

import (
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"gorm.io/gorm"
)

func paginate[T any](query *gorm.DB, params stores.ListParams) (*stores.PaginatedResult[T], error) {
	params = params.Normalize()

	var total int64
	if err := query.Session(&gorm.Session{}).Select("*").Count(&total).Error; err != nil {
		return nil, translateDatabaseError("count records", err)
	}

	items := make([]T, 0)
	if err := query.Session(&gorm.Session{}).
		Limit(params.Limit()).
		Offset(params.Offset()).
		Find(&items).Error; err != nil {
		return nil, translateDatabaseError("list records", err)
	}

	return &stores.PaginatedResult[T]{
		Items:      items,
		Total:      total,
		Page:       params.Page,
		PageSize:   params.PageSize,
		TotalPages: params.TotalPages(total),
	}, nil
}
