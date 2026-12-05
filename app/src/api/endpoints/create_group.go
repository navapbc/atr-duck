package endpoints

import (
	"uuid"

	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/base"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/embedfs"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/metabase"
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

	app, mb, err, baseError := Boilerplate(c)
	if baseError != base.NoError {
		ServerError(c, err, baseError)
		return
	}

	groupId := uuid.NewV4().String()
	_, err = metabase.Exec(mb, embedfs.EmbeddedEndpoints.GetOrPanic("create_group"), []embedfs.EmbeddedParam{
		{Name: "app_id", Value: app.AppId, Type: embedfs.EmbeddedString},
		{Name: "key_id", Value: app.KeyId, Type: embedfs.EmbeddedString},
		{Name: "group_id", Value: groupId, Type: embedfs.EmbeddedString},
		{Name: "group_name", Value: clb.GroupName, Type: embedfs.EmbeddedString},
	})
	if err != nil {
		ServerError(c, err, base.CouldNotCreateGroup)
	}

	GenericResponse(c, "group created", types.M{
		"group_id": groupId,
	})
}
