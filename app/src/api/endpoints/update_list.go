package endpoints

import (
	"fmt"
	"strings"
	"time"

	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/base"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/constants"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/embedfs"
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
	ListUpdateBulkDelete
)

func ListReplaceWholesale(c *gin.Context) {
	ListUpdate(c, ListUpdateReplaceWholesale)
}

func ListBulkAdd(c *gin.Context) {
	ListUpdate(c, ListUpdateBulkAdd)
}

func ListBulkDelete(c *gin.Context) {
	ListUpdate(c, ListUpdateBulkDelete)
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
	defer mb.Close()

	err = mb.BeginTransaction()
	if err != nil {
		ServerError(c, err, base.CouldNotBeginTransaction)
		return
	}
	defer func() {
		if err != nil {
			zap.L().Error("have to roll back!", zap.Error(err))
			err = mb.RollbackTransaction()
			if err != nil {
				zap.L().Error("it gets worse! cannot roll back!", zap.Error(err))
				panic("panicking because we cannot roll back")
			}
		}
	}()

	// If we are replacing the list wholesale, we have to delete the list first.
	if source == ListUpdateReplaceWholesale {
		_, err = mb.Exec("DELETE FROM lake.member WHERE groupId = $groupId;",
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

	// sql := "fail"
	// errMsg := base.CouldNotInsertMember
	// switch source {
	// case ListUpdateReplaceWholesale:
	// 	sql = "add_member"
	// case ListUpdateBulkAdd:
	// 	sql = "add_member"
	// 	errMsg = base.CouldNotInsertMember
	// case ListUpdateBulkDelete:
	// 	sql = "delete_member"
	// 	errMsg = base.CouldNotDeleteMember
	// default:
	// 	panic("must have valid member update strategy")
	// }

	// Form a single insert for all of the members
	manyMembers := make([]string, 0)
	manyAttributions := make([]string, 0)
	manyMemberIds := make([]string, 0)

	for _, member := range ulb.Members {
		// memberParams := []embedfs.EmbeddedParam{
		// 	{Name: "appId", Value: app.AppId, Type: embedfs.EmbeddedString},
		// 	{Name: "keyId", Value: app.KeyId, Type: embedfs.EmbeddedString},
		// 	{Name: "groupId", Value: groupId, Type: embedfs.EmbeddedString},
		// 	{Name: "memberId", Value: member.Entity.Reference, Type: embedfs.EmbeddedString},
		// 	{Name: "memberName", Value: member.Entity.Display, Type: embedfs.EmbeddedString},
		// 	{Name: "providerNpi", Value: ulb.ProviderNpi, Type: embedfs.EmbeddedString},
		// 	{Name: "patientReference", Value: member.Entity.Reference, Type: embedfs.EmbeddedString},
		// 	{Name: "providerReference", Value: ulb.ProviderReference, Type: embedfs.EmbeddedString},
		// 	{Name: "periodStart", Value: member.Period.Start, Type: embedfs.EmbeddedTime},
		// 	{Name: "periodEnd", Value: member.Period.End, Type: embedfs.EmbeddedTime},
		// }
		// _, err = mb.Exec(embedfs.EmbeddedEndpoints.GetOrPanic(sql), memberParams)

		// --   $keyId,
		// --   $groupId,
		// --   $memberId,
		// --   $memberName,
		// --   $patientReference,
		// --   $providerReference,
		// --   $periodStart,
		// --   $periodEnd
		if source == ListUpdateBulkAdd || source == ListUpdateReplaceWholesale {
			manyMembers = append(manyMembers, fmt.Sprintf(`('%s', '%s', '%s', '%s', '%s', '%s', '%s', '%s')`,
				app.KeyId,
				groupId,
				member.Entity.Reference,
				member.Entity.Display,
				member.Entity.Reference,
				ulb.ProviderReference,
				member.Period.Start,
				member.Period.End,
			))
			// -- ($keyId, $appId, $groupId, $memberId);
			manyAttributions = append(manyAttributions, fmt.Sprintf(`('%s', '%s', '%s', '%s')`,
				app.KeyId,
				app.AppId,
				groupId,
				member.Entity.Reference,
			))

		}
		if source == ListUpdateBulkDelete {
			manyMemberIds = append(manyMemberIds, fmt.Sprintf(`'%s'`, member.Entity.Reference))
		}
	}

	if source == ListUpdateBulkAdd || source == ListUpdateBulkDelete || source == ListUpdateReplaceWholesale {
		sql := "FAIL"
		switch source {
		case ListUpdateBulkAdd, ListUpdateReplaceWholesale:
			sql = "add_many_members"
		case ListUpdateBulkDelete:
			sql = "delete_many_members"
		}
		zap.L().Info("update list", zap.String("sql", sql))
		_, err = mb.Exec(embedfs.EmbeddedEndpoints.GetOrPanic(sql),
			[]embedfs.EmbeddedParam{
				{Name: "appId", Value: app.AppId, Type: embedfs.EmbeddedString},
				{Name: "keyId", Value: app.KeyId, Type: embedfs.EmbeddedString},
				{Name: "groupId", Value: groupId, Type: embedfs.EmbeddedString},
				{Name: "manyMembers", Value: strings.Join(manyMembers, ","), Type: embedfs.EmbeddedString},
				{Name: "manyAttributions", Value: strings.Join(manyAttributions, ","), Type: embedfs.EmbeddedString},
				{Name: "manyMemberIds", Value: strings.Join(manyMemberIds, ","), Type: embedfs.EmbeddedString},
			})
		if err != nil {
			ServerError(c, err, base.CouldNotModifyMany)
			return
		}
	}

	err = mb.EndTransaction()
	if err != nil {
		ServerError(c, err, base.CouldNotEndTransaction)
		return
	}

	err = Checkpoint(app, mb)
	if err != nil {
		ServerError(c, err, base.FailedToCheckpoint)
		return
	}

	GenericResponse(c, "members added", types.M{
		"id":      app.AppId,
		"groupId": groupId,
		"added":   len(ulb.Members),
	})
}
