package axernel

import (
	"iter"
	"net/http"
)

const listPageSize = 100

type pageResult[T any] interface {
	GetItems() []T
	GetTotalPages() int32
}

type pageRequest[R, P any] interface {
	Page(int32) R
	PageSize(int32) R
	Execute() (P, *http.Response, error)
}

func listAll[Item, Generated any, P pageResult[Generated], R pageRequest[R, P]](
	request R, convert func(*Generated) *Item,
) iter.Seq2[*Item, error] {
	return func(yield func(*Item, error) bool) {
		for page := int32(1); ; page++ {
			result, response, err := request.Page(page).PageSize(listPageSize).Execute()
			if err != nil {
				yield(nil, responseError(response, err))
				return
			}
			for _, item := range result.GetItems() {
				if !yield(convert(&item), nil) {
					return
				}
			}
			if page >= result.GetTotalPages() {
				return
			}
		}
	}
}
