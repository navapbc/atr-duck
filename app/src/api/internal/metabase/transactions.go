package metabase

import "go.uber.org/zap"

func BeginTransaction(M *Metabase) {
	zap.L().Debug("== BEGIN TRANSACTION ==")
	M.GetDB().Exec("BEGIN TRANSACTION;")
}

func EndTransaction(M *Metabase) {
	zap.L().Debug("== END TRANSACTION ==")
	M.GetDB().Exec("COMMIT;")
}

func AbortTransaction(M *Metabase) {
	zap.L().Debug("== ABORT TRANSACTION ==")
	M.GetDB().Exec("ABORT;")
}
