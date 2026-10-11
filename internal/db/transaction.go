package db

import (
	"context"

	"gorm.io/gorm"
)

type transactionContextKey struct{}

func CtxWithTransaction(ctx context.Context, tx *gorm.DB) context.Context {
	return context.WithValue(ctx, transactionContextKey{}, tx)
}

func TxFromContext(ctx context.Context) *gorm.DB {
	tx, _ := ctx.Value(transactionContextKey{}).(*gorm.DB)
	return tx
}
