package endpoints

import (
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/base"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/constants"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/embedfs"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/metabase"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/types"
	"github.com/gin-gonic/gin"
)

type AddMemberBody struct {
	UUID   string `json:"uuid" binding:"required"`
	BeneSk string `json:"bene_sk" binding:"required"`
}

func AddMember(c *gin.Context) {
	var amb AddMemberBody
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
	cp := &metabase.OpenParams{
		App:  app,
		UUID: amb.UUID,
	}
	mb, err := metabase.NewOpenDatabase(cp)
	if err != nil {
		ServerError(c, err, "could not init db")
		return
	}
	err = mb.Open(metabase.OpenExistingOnly)
	if err != nil {
		ServerError(c, err, "could not open db")
		return
	}

	metabase.Exec(mb, embedfs.EmbeddedEndpoints.GetOrPanic("add_member"),
		[]embedfs.EmbeddedParam{
			{Name: "key_id", Value: app.KeyId, Type: embedfs.EmbeddedString},
			{Name: "bene_sk", Value: amb.BeneSk, Type: embedfs.EmbeddedString},
		})
	mb.Close()

	GenericResponse(c, "member added", types.M{
		"id": cp.UUID,
	})
}
