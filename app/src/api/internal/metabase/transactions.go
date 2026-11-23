package metabase

import (
	"context"

	_ "github.com/duckdb/duckdb-go/v2"

	"go.uber.org/zap"
)

func BeginTransaction(M *Metabase) error {
	zap.L().Debug("== BEGIN TRANSACTION ==")
	tx, err := M.GetDB().BeginTx(context.Background(), nil)
	// M.GetDB().Exec("BEGIN TRANSACTION;")
	if err != nil {
		return err
	}
	M.tx = tx
	return nil
}

func EndTransaction(M *Metabase) error {
	zap.L().Debug("== END TRANSACTION ==")
	// M.GetDB().Exec("COMMIT;")
	err := M.tx.Commit()
	M.tx = nil
	if err != nil {
		return err
	}
	return nil
}

func RollbackTransaction(M *Metabase) error {
	zap.L().Debug("== ABORT TRANSACTION ==")
	err := M.tx.Rollback()
	M.tx = nil
	if err != nil {
		return err
	}
	return nil
}
