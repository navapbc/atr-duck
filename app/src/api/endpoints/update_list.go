package endpoints

import (
	"time"

	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/base"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/constants"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/embedfs"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/metabase"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/types"
	"github.com/gin-gonic/gin"
)

type Entity struct {
	Reference string `json:"reference" binding:"required"`
	Display   string `json:"display" binding:"omitempty"`
}

type Period struct {
	Start time.Time `json:"start" binding:"omitempty"`
	End   time.Time `json:"end" binding:"omitempty"`
}

type Member struct {
	Entity   Entity `json:"entity" binding:"required"`
	Period   Period `json:"period" binding:"omitempty"`
	Inactive bool   `json:"inactive" binding:"omitempty"`
}
type UpdateListBody struct {
	Members           []Member `json:"members" binding:"omitempty"`
	ProviderNpi       string   `json:"providerNpi" binding:"omitempty"`
	ProviderReference string   `json:"providerReference" binding:"omitempty"`
}

func UpdateList(c *gin.Context) {
	var ulb UpdateListBody
	if err := c.ShouldBindJSON(&ulb); err != nil {
		BadRequest(c, err, "invalid json")
		return
	}
	groupId := c.Param("id")

	// begin boilerplate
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
	// end boilerplate ; fixme refactor

	err = metabase.BeginTransaction(mb)
	if err != nil {
		ServerError(c, err, "could not begin transaction")
		return
	}
	defer func() {
		if err != nil {
			metabase.RollbackTransaction(mb)
		}
	}()

	_, err = metabase.Exec(mb, "DELETE FROM lake.member WHERE groupId = $groupId;",
		[]embedfs.EmbeddedParam{
			{Name: "keyId", Value: app.KeyId, Type: embedfs.EmbeddedString},
			{Name: "groupId", Value: groupId, Type: embedfs.EmbeddedString},
		})
	if err != nil {
		ServerError(c, err, "could not delete list")
		return
	}
	for _, member := range ulb.Members {
		_, err = metabase.Exec(mb, embedfs.EmbeddedEndpoints.GetOrPanic("add_member"),
			[]embedfs.EmbeddedParam{
				{Name: "keyId", Value: app.KeyId, Type: embedfs.EmbeddedString},
				{Name: "groupId", Value: groupId, Type: embedfs.EmbeddedString},
				{Name: "memberId", Value: member.Entity.Reference, Type: embedfs.EmbeddedString},
				{Name: "memberName", Value: member.Entity.Display, Type: embedfs.EmbeddedString},
				{Name: "providerNpi", Value: ulb.ProviderNpi, Type: embedfs.EmbeddedString},
				{Name: "patientReference", Value: member.Entity.Reference, Type: embedfs.EmbeddedString},
				{Name: "providerReference", Value: ulb.ProviderReference, Type: embedfs.EmbeddedString},
				{Name: "periodStart", Value: member.Period.Start, Type: embedfs.EmbeddedTime},
				{Name: "periodEnd", Value: member.Period.End, Type: embedfs.EmbeddedTime},
			})
		if err != nil {
			ServerError(c, err, "could not insert member")
			return
		}
	}
	err = metabase.EndTransaction(mb)
	if err != nil {
		ServerError(c, err, "could not end transaction")
		return
	}
	err = mb.Close()
	if err != nil {
		ServerError(c, err, "could not close db")
		return
	}

	GenericResponse(c, "members added", types.M{
		"id":      cp.App.AppId,
		"groupId": groupId,
		"added":   len(ulb.Members),
	})
}
