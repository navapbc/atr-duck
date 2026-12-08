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
	mb, err, errMsg := Boilerplate(app)
	if err != nil {
		ServerError(c, err, errMsg)
	}
	defer mb.Close()

	// err = mb.BeginTransaction()
	// if err != nil {
	// 	ServerError(c, err, base.CouldNotBeginTransaction)
	// 	return
	// }
	// defer func() {
	// 	if err != nil {
	// 		zap.L().Error("have to roll back!", zap.Error(err))
	// 		err = mb.RollbackTransaction()
	// 		if err != nil {
	// 			zap.L().Error("it gets worse! cannot roll back!", zap.Error(err))
	// 			panic("panicking because we cannot roll back")
	// 		}
	// 	}
	// }()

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

	manyMembers := make([]string, 0)
	manyAttributions := make([]string, 0)
	manyMemberIds := make([]string, 0)

	for _, member := range ulb.Members {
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
		switch source {
		case ListUpdateBulkAdd, ListUpdateReplaceWholesale:
			_, err = mb.Exec(embedfs.EmbeddedEndpoints.GetOrPanic("add_many_members"),
				[]embedfs.EmbeddedParam{
					{Name: "manyMembers", Value: strings.Join(manyMembers, ","), Type: embedfs.EmbeddedString},
				})
			if err != nil {
				ServerError(c, err, base.CouldNotModifyMany)
				return
			}
			_, err = mb.Exec(embedfs.EmbeddedEndpoints.GetOrPanic("add_many_attributions"),
				[]embedfs.EmbeddedParam{
					{Name: "manyAttributions", Value: strings.Join(manyAttributions, ","), Type: embedfs.EmbeddedString},
				})
			if err != nil {
				ServerError(c, err, base.CouldNotModifyMany)
				return
			}
		case ListUpdateBulkDelete:
			_, err = mb.Exec(embedfs.EmbeddedEndpoints.GetOrPanic("delete_many_members"),
				[]embedfs.EmbeddedParam{
					{Name: "appId", Value: app.AppId, Type: embedfs.EmbeddedString},
					{Name: "groupId", Value: groupId, Type: embedfs.EmbeddedString},
					{Name: "manyMemberIds", Value: strings.Join(manyMemberIds, ","), Type: embedfs.EmbeddedString},
				})
			if err != nil {
				ServerError(c, err, base.CouldNotModifyMany)
				return
			}
		}
	}

	// err = mb.EndTransaction()
	// if err != nil {
	// 	ServerError(c, err, base.CouldNotEndTransaction)
	// 	return
	// }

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
