package metabase

import (
	"database/sql"
	"path"
	"strings"

	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/embedfs"
	"github.com/spf13/viper"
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

func ExecNoLock(im *Metabase, theSql string, params []embedfs.EmbeddedParam) (sql.Result, error) {
	var args []any = make([]any, 0)
	var err error

	args, err = PrepareNamedArgs(theSql, params)
	if err != nil {
		zap.L().Error("error in PrepareNamedArgs", zap.Error(err))
		return nil, err
	}

	replacer := strings.NewReplacer(
		"{{_app}}", im.config.GetApp().AppId,
		"{{_datapath}}", path.Join(viper.GetString("storage.path"), im.config.GetApp().AppId),
		// A separate bucket for everyone
		// "{{_datapath}}", fmt.Sprintf("s3://%s", im.config.GetApp().AppId),
	)

	copyQ := replacer.Replace(theSql)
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

func Exec(im *Metabase, theSql string, params []embedfs.EmbeddedParam) (sql.Result, error) {
	im.Lock("Exec")
	// Split the SQL into multiple queries
	queries := strings.Split(theSql, ";")
	var res sql.Result
	var err error

	for _, q := range queries {
		trimmed := strings.TrimSpace(q)
		if len(trimmed) > 0 && !isComment(trimmed) {
			zap.L().Debug("query", zap.String("q", trimmed))
			res, err = ExecNoLock(im, trimmed, params)
			if err != nil {
				return nil, err
			}
		}
	}
	im.Flush()
	im.Unlock("Exec")

	// Returns the last result of a set of queries
	return res, nil
}
