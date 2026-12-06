package db

import "context"

type postCommitContextKey struct{}

type PostCommitHooks struct {
	hooks []func()
}

func CtxWithPostCommitHooks(ctx context.Context) (context.Context, *PostCommitHooks) {
	hooks := &PostCommitHooks{}
	return context.WithValue(ctx, postCommitContextKey{}, hooks), hooks
}

func OnPostCommit(ctx context.Context, fn func()) {
	hooks, _ := ctx.Value(postCommitContextKey{}).(*PostCommitHooks)
	if hooks == nil {
		fn()
		return
	}
	hooks.hooks = append(hooks.hooks, fn)
}

func (h *PostCommitHooks) Run() {
	hooks := h.hooks
	h.hooks = nil
	for _, fn := range hooks {
		fn()
	}
}
