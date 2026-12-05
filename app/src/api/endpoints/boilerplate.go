package endpoints

import (
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/base"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/constants"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/metabase"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/types"
	"github.com/gin-gonic/gin"
)

func Boilerplate(c *gin.Context) (*types.App, *metabase.Metabase, error, base.ErrorMessage) {

	// We need the AppId and KeyId, which the middleware attached
	app := types.App{
		AppId: base.GetOrPanic(c, constants.ITSLOG_APPID),
		KeyId: base.GetOrPanic(c, constants.ITSLOG_KEYID),
	}
	// Open an existing DB

	var mb *metabase.Metabase
	var err error

	cp := &metabase.LakeParams{
		App: app,
	}
	mb, err = metabase.NewLakeDatabase(cp)
	if err != nil {
		// ServerError(c, err, base.CouldNotInitDB)
		return nil, nil, err, base.CouldNotInitDB
	}
	err = mb.Open(metabase.OpenLake)
	if err != nil {
		// ServerError(c, err, base.CouldNotOpenDB)
		return nil, nil, err, base.CouldNotOpenDB
	}

	return &app, mb, nil, base.NoError
}
