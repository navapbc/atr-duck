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
	AtrList string `json:"atr_list" binding:"required"`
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

	cp := &metabase.LakeParams{
		App: app,
	}
	mb, err = metabase.NewLakeDatabase(cp)
	if err != nil {
		ServerError(c, err, "could not init db")
		return
	}
	err = mb.Open(metabase.OpenLake)
	if err != nil {
		ServerError(c, err, "could not open db")
		return
	}

	rows, err := metabase.Query(mb, embedfs.EmbeddedEndpoints.GetOrPanic("read_list"),
		[]embedfs.EmbeddedParam{
			{Name: "atr_list", Value: string(amb.AtrList), Type: embedfs.EmbeddedString},
		})
	if err != nil {
		ServerError(c, err, "error reading list")
		return
	}
	if rows.Err() != nil {
		ServerError(c, err, "error reading rows")
		return
	}

	benes := make([]string, 0)
	for rows.Next() {
		var benesk string
		rows.Scan(&benesk)
		benes = append(benes, benesk)
	}
	mb.Close()

	GenericResponse(c, "read list", types.M{
		"benes": benes,
	})
}
