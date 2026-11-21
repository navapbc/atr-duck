package endpoints

import (
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/base"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/constants"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/embedfs"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/metabase"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/types"
	"github.com/gin-gonic/gin"
)

type ReadListBody struct {
	UUID  string `json:"uuid" binding:"required"`
	State string `json:"state" binding:"required,oneof=open snap"`
}

func ReadList(c *gin.Context) {
	var amb ReadListBody
	if err := c.ShouldBindJSON(&amb); err != nil {
		BadRequest(c, err, "invalid json")
		return
	}

	// We need the AppId and KeyId, which the middleware attached
	app := types.App{
		AppId: base.GetOrPanic(c, constants.ITSLOG_APPID),
		KeyId: base.GetOrPanic(c, constants.ITSLOG_KEYID),
	}
	// Open an existing DB

	var mb *metabase.Metabase
	var err error

	switch amb.State {
	case "open":
		cp := &metabase.OpenParams{
			App:  app,
			UUID: amb.UUID,
		}
		mb, err = metabase.NewOpenDatabase(cp)
		if err != nil {
			ServerError(c, err, "could not init db")
			return
		}
	case "snap":
		cp := &metabase.SnapParams{
			App:  app,
			UUID: amb.UUID,
		}
		mb, err = metabase.NewSnapDatabase(cp)
		if err != nil {
			ServerError(c, err, "could not init db")
			return
		}

	}
	err = mb.Open(metabase.OpenExistingOnly)
	if err != nil {
		ServerError(c, err, "could not open db")
		return
	}

	rows, err := metabase.Query(mb, embedfs.EmbeddedEndpoints.GetOrPanic("read_list"),
		[]embedfs.EmbeddedParam{})
	if err != nil {
		ServerError(c, err, "error reading list")
	}
	if rows.Err() != nil {
		ServerError(c, err, "error reading rows")
	}

	benes := make([]string, 0)
	for rows.Next() {
		var benesk string
		rows.Scan(&benesk)
		benes = append(benes, benesk)
	}
	mb.Close()

	GenericResponse(c, "read list", types.M{
		"state": amb.State,
		"benes": benes,
	})
}
