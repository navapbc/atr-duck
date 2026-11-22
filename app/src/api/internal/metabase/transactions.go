package metabase

import (
	"context"

	_ "github.com/duckdb/duckdb-go/v2"

	"go.uber.org/zap"
)

func BeginTransaction(M *Metabase) {
	zap.L().Debug("== BEGIN TRANSACTION ==")
	tx, err := M.GetDB().BeginTx(context.Background(), nil)
	// M.GetDB().Exec("BEGIN TRANSACTION;")
	if err != nil {
		zap.L().Fatal("could not init transaction")
	}
	M.tx = tx
}

func EndTransaction(M *Metabase) {
	zap.L().Debug("== END TRANSACTION ==")
	// M.GetDB().Exec("COMMIT;")
	err := M.tx.Commit()
	if err != nil {
		zap.L().Fatal("could not commit transaction")
	}
	M.tx = nil
}
