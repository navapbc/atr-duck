package endpoints

import (
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/base"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/constants"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/embedfs"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/metabase"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/types"
	"github.com/gin-gonic/gin"
)

type DeleteMemberBody struct {
	MemberId          string `json:"memberId" binding:"required"`
	ProviderNpi       string `json:"providerNpi" binding:"omitempty"`
	PatientReference  string `json:"patientReference" binding:"omitempty"`
	ProviderReference string `json:"providerReference" binding:"omitempty"`
	// CoverageReference string `json:"coverageReference" binding:"omitempty"`
}

func DeleteMember(c *gin.Context) {
	var dmb DeleteMemberBody
	if err := c.ShouldBindJSON(&dmb); err != nil {
		BadRequest(c, err, "invalid json")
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
		ServerError(c, err, "could not init db")
		return
	}
	err = mb.Open(metabase.OpenLake)
	if err != nil {
		ServerError(c, err, "could not open db")
		return
	}

	res, err := metabase.Exec(mb, embedfs.EmbeddedEndpoints.GetOrPanic("delete_member"),
		[]embedfs.EmbeddedParam{
			{Name: "groupId", Value: groupId, Type: embedfs.EmbeddedString},
			{Name: "memberId", Value: dmb.MemberId, Type: embedfs.EmbeddedString},
			{Name: "providerNpi", Value: dmb.ProviderNpi, Type: embedfs.EmbeddedString},
			{Name: "patientReference", Value: dmb.PatientReference, Type: embedfs.EmbeddedString},
			{Name: "providerReference", Value: dmb.ProviderReference, Type: embedfs.EmbeddedString},
			// {Name: "coverageReference", Value: dmb.CoverageReference, Type: embedfs.EmbeddedString},
		})
	mb.Close()
	if err != nil {
		ServerError(c, err, "error in deleting")
		return
	}

	var count int64
	if res != nil {
		count, err = res.RowsAffected()
		if err != nil {
			ServerError(c, err, "cannot get rows affected")
			return
		}
	} else {
		count = -1
	}

	GenericResponse(c, "members removed", types.M{
		"id":    cp.App.AppId,
		"count": count,
	})
}
