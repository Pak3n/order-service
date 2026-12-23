package rcpostgres

import (
	"context"

	"gorm.io/gorm"
)

type contextKeyTx struct{}

var txKey contextKeyTx

func getTxFromCtx(ctx context.Context) *gorm.DB {
	val := ctx.Value(txKey)
	if val == nil {
		return nil
	}
	tx, ok := val.(*gorm.DB)
	if !ok {
		return nil
	}
	return tx
}

func ctxWithTx(ctx context.Context, tx *gorm.DB) context.Context {
	return context.WithValue(ctx, txKey, tx)
}
