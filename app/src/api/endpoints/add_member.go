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
	MemberId          string `json:"memberId" binding:"omitempty"`
	ProviderNpi       string `json:"providerNpi" binding:"omitempty"`
	PatientReference  string `json:"patientReference" binding:"omitempty"`
	ProviderReference string `json:"providerReference" binding:"omitempty"`
	AttributionPeriod string `json:"attributionPeriod" binding:"omitempty"`
}

func AddMember(c *gin.Context) {
	var amb AddMemberBody
	if err := c.ShouldBindJSON(&amb); err != nil {
		BadRequest(c, err, base.InvalidJson)
		return
	}
	groupId := c.Param("id")

	// We need the AppId and KeyId, which the middleware attached
	app := types.App{
		AppId: base.GetOrPanic(c, constants.ITSLOG_APPID),
		KeyId: base.GetOrPanic(c, constants.ITSLOG_KEYID),
	}

	cp := &metabase.LakeParams{
		App: app,
	}
	mb, err := metabase.NewLakeDatabase(cp)
	if err != nil {
		ServerError(c, err, base.CouldNotInitDB)
		return
	}
	err = mb.Open(metabase.OpenLake)
	if err != nil {
		ServerError(c, err, base.CouldNotOpenDB)
		return
	}

	metabase.Exec(mb, embedfs.EmbeddedEndpoints.GetOrPanic("add_member"),
		[]embedfs.EmbeddedParam{
			{Name: "keyId", Value: app.KeyId, Type: embedfs.EmbeddedString},
			{Name: "groupId", Value: groupId, Type: embedfs.EmbeddedString},
			{Name: "memberId", Value: amb.MemberId, Type: embedfs.EmbeddedString},
			{Name: "providerNpi", Value: amb.ProviderNpi, Type: embedfs.EmbeddedString},
			{Name: "patientReference", Value: amb.PatientReference, Type: embedfs.EmbeddedString},
			{Name: "providerReference", Value: amb.ProviderReference, Type: embedfs.EmbeddedString},
			{Name: "attributionPeriod", Value: amb.AttributionPeriod, Type: embedfs.EmbeddedString},
		})
	mb.Close()

	GenericResponse(c, "member added", types.M{
		"id":       cp.App.AppId,
		"memberId": amb.MemberId,
	})
}
