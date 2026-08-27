package store

import (
	"context"
	"database/sql"
)

type txKey int

const txContextKey txKey = 0

// GetTx returns transaction from context
func GetTx(ctx context.Context) (*sql.Tx, bool) {
	tx, ok := ctx.Value(txContextKey).(*sql.Tx)
	return tx, ok
}

// WithTx adds transaction to context
func WithTx(ctx context.Context, tx *sql.Tx) context.Context {
	return context.WithValue(ctx, txContextKey, tx)
}
