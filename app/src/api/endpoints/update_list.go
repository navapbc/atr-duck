package endpoints

import (
	"time"

	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/base"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/constants"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/embedfs"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/metabase"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/types"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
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

type ListUpdateSource int

const (
	ListUpdateReplaceWholesale ListUpdateSource = iota
	ListUpdateBulkAdd
)

func ListReplaceWholesale(c *gin.Context) {
	ListUpdate(c, ListUpdateReplaceWholesale)
}

func ListBulkAdd(c *gin.Context) {
	ListUpdate(c, ListUpdateBulkAdd)
}

func ListUpdate(c *gin.Context, source ListUpdateSource) {
	var ulb UpdateListBody
	if err := c.ShouldBindJSON(&ulb); err != nil {
		BadRequest(c, err, base.InvalidJson)
		return
	}
	groupId := c.Param("id")

	// begin boilerplate
	// We need the AppId and KeyId, which the middleware attached
	app := types.App{
		AppId: base.GetOrPanic(c, constants.ITSLOG_APPID),
		KeyId: base.GetOrPanic(c, constants.ITSLOG_KEYID),
	}
	mb, err := GetLake(app)
	if err != nil {
		ServerError(c, err, base.CouldNotGetDuckLake)
	}

	err = metabase.BeginTransaction(mb)
	if err != nil {
		ServerError(c, err, base.CouldNotBeginTransaction)
		return
	}
	defer func() {
		if err != nil {
			zap.L().Error("have to roll back!", zap.Error(err))
			err = metabase.RollbackTransaction(mb)
			if err != nil {
				zap.L().Error("it gets worse! cannot roll back!", zap.Error(err))
				panic("panicking because we cannot roll back")
			}
		}
	}()

	// If we are replacing the list wholesale, we have to delete the list first.
	if source == ListUpdateReplaceWholesale {
		_, err = metabase.Exec(mb, "DELETE FROM lake.member WHERE groupId = $groupId;",
			[]embedfs.EmbeddedParam{
				{Name: "keyId", Value: app.KeyId, Type: embedfs.EmbeddedString},
				{Name: "groupId", Value: groupId, Type: embedfs.EmbeddedString},
			})
		if err != nil {
			ServerError(c, err, base.CouldNotDeleteList)
			return
		}
	}

	// Add the members in, no matter what.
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
			ServerError(c, err, base.CouldNotInsertMember)
			return
		}
	}
	err = metabase.EndTransaction(mb)
	if err != nil {
		ServerError(c, err, base.CouldNotEndTransaction)
		return
	}
	err = mb.Close()
	if err != nil {
		ServerError(c, err, base.CouldNotCloseDB)
		return
	}

	GenericResponse(c, "members added", types.M{
		"id":      app.AppId,
		"groupId": groupId,
		"added":   len(ulb.Members),
	})
}
