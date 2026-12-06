package metabase

import (
	"database/sql"

	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/embedfs"
	_ "github.com/duckdb/duckdb-go/v2"
	"go.uber.org/zap"
)

//	#######  ##     ## ######## ########  ##    ##
//
// ##     ## ##     ## ##       ##     ##  ##  ##
// ##     ## ##     ## ##       ##     ##   ####
// ##     ## ##     ## ######   ########     ##
// ##  ## ## ##     ## ##       ##   ##      ##
// ##    ##  ##     ## ##       ##    ##     ##
//
//	##### ##  #######  ######## ##     ##    ##

func (m *Metabase) Query(theSql string, params []embedfs.EmbeddedParam) (*sql.Rows, error) {

	m.Lock("Query")
	res, err := m.QueryNoLock(theSql, params)
	m.Unlock("Query")
	return res, err
}

func (m *Metabase) QueryNoLock(theSql string, params []embedfs.EmbeddedParam) (*sql.Rows, error) {

	args, err := PrepareNamedArgs(theSql, params)
	if err != nil {
		zap.L().Error("error in PrepareNamedArgs", zap.Error(err))
		return nil, err
	}
	zap.L().Debug("running query", zap.String("q", theSql), zap.Any("args", args))
	// res, err := m.GetDB().Query(theSql, args)

	res, err := m.GetDB().Query(theSql, args...)
	if err != nil {
		return nil, err
	}
	return res, nil

}

//  #######  ##     ## ######## ########  ##    ## ########   #######  ##      ##
// ##     ## ##     ## ##       ##     ##  ##  ##  ##     ## ##     ## ##  ##  ##
// ##     ## ##     ## ##       ##     ##   ####   ##     ## ##     ## ##  ##  ##
// ##     ## ##     ## ######   ########     ##    ########  ##     ## ##  ##  ##
// ##  ## ## ##     ## ##       ##   ##      ##    ##   ##   ##     ## ##  ##  ##
// ##    ##  ##     ## ##       ##    ##     ##    ##    ##  ##     ## ##  ##  ##
//  ##### ##  #######  ######## ##     ##    ##    ##     ##  #######   ###  ###

func (m *Metabase) QueryRow(theSql string, params []embedfs.EmbeddedParam) *sql.Row {
	var row *sql.Row
	m.Lock("QueryRow")

	args, err := PrepareNamedArgs(theSql, params)
	if err != nil {
		zap.L().Error("error in PrepareNamedArgs", zap.Error(err))
		m.Unlock("QueryRow")
		return nil
	}
	row = m.GetDB().QueryRow(theSql, args...)
	m.Unlock("QueryRow")

	return row
}
