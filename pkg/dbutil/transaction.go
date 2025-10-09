package dbutil

import (
	"github.com/jmoiron/sqlx"
	"github.com/sterrlia/shop-api-go/pkg/loggers"
)

type TxFunc[T any] func(*sqlx.Tx) (T, error)

func WrapInTransaction[T any](db *sqlx.DB, fn TxFunc[T]) (T, error) {
	var zero T 
	var err error

	tx, err := db.Beginx()
	if err != nil {
		return zero, err
	}

	defer endTransaction(tx, &err)

	result, err := fn(tx)
	if err != nil {
		return zero, err
	}

	return result, nil
}

func endTransaction(tx *sqlx.Tx, err *error) {
	logger := loggers.Zap()

	if p := recover(); p != nil {
		rerr := tx.Rollback()
		if rerr != nil {
			logger.Errorw("Failed to rollback transaction", "error", err)
		}

		panic(p)
	} else if err != nil {
		rerr := tx.Rollback()
		if rerr != nil {
			logger.Errorw("Failed to rollback transaction", "error", err)
		}
	} else {
		cerr := tx.Commit()
		if cerr != nil {
			logger.Errorw("Failed to commit transaction", "error", err)
		}
	}
}
