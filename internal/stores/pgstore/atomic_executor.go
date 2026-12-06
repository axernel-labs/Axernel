package pgstore

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"gorm.io/gorm"
)

type AtomicExecutorSpec struct {
	SessionFactory db.SessionFactory
}

type atomicExecutor struct {
	sessionFactory db.SessionFactory
}

func NewAtomicExecutor(spec AtomicExecutorSpec) stores.AtomicExecutor {
	return &atomicExecutor{
		sessionFactory: spec.SessionFactory,
	}
}

func (a *atomicExecutor) WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	if db.TxFromContext(ctx) != nil {
		return fn(ctx)
	}

	hookCtx, hooks := db.CtxWithPostCommitHooks(ctx)
	var callbackErr error
	err := a.sessionFactory.New(ctx).Transaction(func(tx *gorm.DB) error {
		txCtx := db.CtxWithTransaction(hookCtx, tx)
		callbackErr = fn(txCtx)
		return callbackErr
	})

	switch {
	case callbackErr != nil:
		return callbackErr
	case err != nil:
		return translateDatabaseError("execute transaction", err)
	default:
		hooks.Run()
		return nil
	}
}
