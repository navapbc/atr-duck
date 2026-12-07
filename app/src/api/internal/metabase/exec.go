package metabase

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/embedfs"
	"go.uber.org/zap"
)

func GetArg(name string, params []embedfs.EmbeddedParam) string {
	for _, p := range params {
		if p.Name == name {
			return p.Value.(string)
		}
	}
	zap.L().Error("could not find name in params", zap.String("name", name))
	return "NOARGVALUE"
}

func (im *Metabase) ExecNoLock(theSql string, params []embedfs.EmbeddedParam) (sql.Result, error) {
	var args []any = make([]any, 0)
	var err error

	// params = append(params, embedfs.EmbeddedParam{
	// 	Name: "_app", Value: im.config.GetApp().AppId, Type: embedfs.EmbeddedString,
	// })
	// params = append(params, embedfs.EmbeddedParam{
	// 	Name: "_datapath", Value: path.Join(viper.GetString("storage.path"), im.config.GetApp().AppId), Type: embedfs.EmbeddedString,
	// })

	// Do mustache replacement
	staches := make([]string, 0)
	for _, param := range params {
		staches = append(staches, "{{"+param.Name+"}}")
		staches = append(staches, fmt.Sprintf("%s", param.Value))
	}
	replacer := strings.NewReplacer(staches...)
	copyQ := replacer.Replace(theSql)

	args, err = PrepareNamedArgs(theSql, params)
	if err != nil {
		zap.L().Error("error in PrepareNamedArgs", zap.Error(err))
		return nil, err
	}

	zap.L().Debug("substituted query",
		zap.String("copyQ", copyQ),
		zap.Any("args", args),
		zap.Any("staches", staches))

	var res sql.Result
	if im.tx != nil {
		res, err = im.tx.Exec(copyQ, args...)
		if err != nil {
			zap.L().Error("Exec TX failure",
				zap.String("name", theSql),
				zap.Any("params", params),
				zap.Any("args", args),
				zap.Error(err))
		}

	} else {
		res, err = im.GetDB().Exec(copyQ, args...)
		if err != nil {
			zap.L().Error("Exec failure",
				zap.String("name", theSql),
				zap.Any("params", params),
				zap.Any("args", args),
				zap.Error(err))
		}
	}
	zap.L().Debug("executed statement", zap.String("sql", copyQ))
	return res, err

}

// ######## ##     ## ########  ######
// ##        ##   ##  ##       ##    ##
// ##         ## ##   ##       ##
// ######      ###    ######   ##
// ##         ## ##   ##       ##
// ##        ##   ##  ##       ##    ##
// ######## ##     ## ########  ######

func isComment(q string) bool {
	return strings.HasPrefix(q, "--")
}

func (im *Metabase) Exec(theSql string, params []embedfs.EmbeddedParam) (sql.Result, error) {
	im.Lock("Exec")
	// Split the SQL into multiple queries
	queries := strings.Split(theSql, ";")
	var res sql.Result
	var err error

	for _, q := range queries {
		trimmed := strings.TrimSpace(q)
		if len(trimmed) > 0 && !isComment(trimmed) {
			zap.L().Debug("query", zap.String("q", trimmed))
			res, err = im.ExecNoLock(trimmed, params)
			if err != nil {
				return nil, err
			}
		}
	}
	// 20261207 DUCKLAKE QUESTION
	// When using DuckDB, it make sense to flush, because that sent
	// writes to the filesystem. In DuckLake, it has different meanings.
	// Commenting out this flush for now.
	// im.Flush()
	im.Unlock("Exec")

	// Returns the last result of a set of queries
	return res, nil
}
