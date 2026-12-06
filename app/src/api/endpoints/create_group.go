package endpoints

import (
	"uuid"

	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/base"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/constants"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/embedfs"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/types"
	"github.com/gin-gonic/gin"
)

type CreateListBody struct {
	GroupName string `json:"group_name" binding:"required"`
}

func CreateGroup(c *gin.Context) {
	var clb CreateListBody
	if err := c.ShouldBindJSON(&clb); err != nil {
		BadRequest(c, err, base.InvalidJson)
		return
	}

	app := types.App{
		AppId: base.GetOrPanic(c, constants.ITSLOG_APPID),
		KeyId: base.GetOrPanic(c, constants.ITSLOG_KEYID),
	}
	mb, err, baseError := Boilerplate(app)
	if baseError != base.NoError {
		ServerError(c, err, baseError)
		return
	}

	groupId := uuid.NewV4().String()
	_, err = mb.Exec(embedfs.EmbeddedEndpoints.GetOrPanic("create_group"), []embedfs.EmbeddedParam{
		{Name: "appId", Value: app.AppId, Type: embedfs.EmbeddedString},
		{Name: "keyId", Value: app.KeyId, Type: embedfs.EmbeddedString},
		{Name: "groupId", Value: groupId, Type: embedfs.EmbeddedString},
		{Name: "groupName", Value: clb.GroupName, Type: embedfs.EmbeddedString},
	})
	if err != nil {
		ServerError(c, err, base.CouldNotCreateGroup)
	}

	GenericResponse(c, "group created", types.M{
		"groupId": groupId,
	})
}
