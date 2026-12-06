package endpoints

import (
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/base"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/metabase"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/types"
)

func Boilerplate(app types.App) (*metabase.Metabase, error, base.ErrorMessage) {

	var mb *metabase.Metabase
	var err error

	cp := &metabase.LakeParams{
		App: app,
	}
	mb, err = metabase.NewLakeDatabase(cp)
	if err != nil {
		// ServerError(c, err, base.CouldNotInitDB)
		return nil, err, base.CouldNotInitDB
	}
	err = mb.Open(metabase.OpenLake)
	if err != nil {
		// ServerError(c, err, base.CouldNotOpenDB)
		return nil, err, base.CouldNotOpenDB
	}

	return mb, nil, base.NoError
}
