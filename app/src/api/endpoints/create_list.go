package endpoints

import (
	"uuid"

	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/base"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/constants"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/metabase"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/types"
	"github.com/gin-gonic/gin"
)

type CreateListPostBody struct {
}

func CreateList(c *gin.Context) {

	// We need the AppId and KeyId, which the middleware attached
	app := types.App{
		AppId: base.GetOrPanic(c, constants.ITSLOG_APPID),
		KeyId: base.GetOrPanic(c, constants.ITSLOG_KEYID),
	}
	// Create a new database, and return the ID.
	cp := &metabase.OpenParams{
		App:  app,
		UUID: uuid.NewV4().String(),
	}
	mb, err := metabase.NewOpenDatabase(cp)
	if err != nil {
		ServerError(c, err, "could not create list")
		return
	}
	err = mb.Open(metabase.CreateNew)
	if err != nil {
		ServerError(c, err, "could not create list")
		return
	}
	mb.Close()

	GenericResponse(c, "list created", types.M{
		"id": cp.UUID,
	})
}
