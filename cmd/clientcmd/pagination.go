package clientcmd

import "net/http"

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

func listAllPages[T any, P pageResult[T], R pageRequest[R, P]](request R) ([]T, error) {
	var items []T
	for page := int32(1); ; page++ {
		result, _, err := request.Page(page).PageSize(listPageSize).Execute()
		if err != nil {
			return nil, err
		}
		items = append(items, result.GetItems()...)
		if page >= result.GetTotalPages() {
			return items, nil
		}
	}
}
