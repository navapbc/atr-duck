package endpoints

import (
	"database/sql"
	"errors"
	"time"

	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/base"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/constants"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/embedfs"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/types"
	"github.com/gin-gonic/gin"
)

func CheckJobStatus(c *gin.Context) {
	jobId := c.Param("id")

	app := types.App{
		AppId: base.GetOrPanic(c, constants.ITSLOG_APPID),
		KeyId: base.GetOrPanic(c, constants.ITSLOG_KEYID),
	}
	mb, err, baseError := Boilerplate(app)
	if baseError != base.NoError {
		ServerError(c, err, baseError)
		return
	}
	defer mb.Close()

	row := mb.QueryRow(
		embedfs.EmbeddedEndpoints.GetOrPanic("job_check"),
		[]embedfs.EmbeddedParam{
			{Name: "appId", Value: app.AppId, Type: embedfs.EmbeddedString},
			{Name: "keyId", Value: app.KeyId, Type: embedfs.EmbeddedString},
			{Name: "jobId", Value: jobId, Type: embedfs.EmbeddedString},
		})
	if row.Err() != nil {
		ServerError(c, err, base.Generic)
		return
	}
	var completed time.Time
	err = row.Scan(&completed)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			ServerError(c, err, base.IncorrectJobId)
			return
		}
		ServerError(c, err, base.Generic)
		return
	}

	// Handle the job not yet done case.
	// Need to check if it is in the started table, but not in the completed table.
	GenericResponse(c, "job status", types.M{
		"completed": completed,
	})
}
