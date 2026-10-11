package stores

import "context"

type AtomicExecutor interface {
	WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}
