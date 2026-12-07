package endpoints

import (
	"time"

	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/base"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/constants"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/embedfs"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/types"
	"github.com/gin-gonic/gin"
)

type AddMemberBody struct {
	MemberId          string    `json:"memberId" binding:"omitempty"`
	MemberName        string    `json:"memberName" binding:"omitempty"`
	PatientReference  string    `json:"patientReference" binding:"omitempty"`
	ProviderReference string    `json:"providerReference" binding:"omitempty"`
	PeriodStart       time.Time `json:"periodStart" binding:"omitempty"`
	PeriodEnd         time.Time `json:"periodEnd" binding:"omitempty"`
}

func AddMember(c *gin.Context) {
	var amb AddMemberBody
	if err := c.ShouldBindJSON(&amb); err != nil {
		BadRequest(c, err, base.InvalidJson)
		return
	}
	groupId := c.Param("id")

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

	mb.BeginTransaction()
	_, err = mb.Exec(embedfs.EmbeddedEndpoints.GetOrPanic("add_member"),
		[]embedfs.EmbeddedParam{
			{Name: "appId", Value: app.AppId, Type: embedfs.EmbeddedString},
			{Name: "keyId", Value: app.KeyId, Type: embedfs.EmbeddedString},
			{Name: "groupId", Value: groupId, Type: embedfs.EmbeddedString},
			{Name: "memberId", Value: amb.MemberId, Type: embedfs.EmbeddedString},
			{Name: "memberName", Value: amb.MemberName, Type: embedfs.EmbeddedString},
			{Name: "patientReference", Value: amb.PatientReference, Type: embedfs.EmbeddedString},
			{Name: "providerReference", Value: amb.ProviderReference, Type: embedfs.EmbeddedString},
			{Name: "periodStart", Value: amb.PeriodStart, Type: embedfs.EmbeddedTime},
			{Name: "periodEnd", Value: amb.PeriodEnd, Type: embedfs.EmbeddedTime},
		})
	if err != nil {
		mb.RollbackTransaction()
		ServerError(c, err, base.CouldNotInsertMember)
		return
	}
	mb.EndTransaction()

	err = Checkpoint(app, mb)
	if err != nil {
		ServerError(c, err, base.FailedToCheckpoint)
		return
	}

	GenericResponse(c, "member added", types.M{
		"id":       app.AppId,
		"memberId": amb.MemberId,
		"groupId":  groupId,
	})
}
