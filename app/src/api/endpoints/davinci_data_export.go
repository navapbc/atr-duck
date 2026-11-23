package endpoints

import (
	"errors"
	"fmt"
	"path"
	"time"

	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/base"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/constants"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/embedfs"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/metabase"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/types"
	"github.com/gin-gonic/gin"
	"github.com/jellydator/ttlcache/v3"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

type Reference struct {
	RefString string `json:"reference" binding:"omitempty"`
	Type      string `json:"type" binding:"omitempty"`
	// Identifiers are a substruct
	// https://hl7.org/fhir/R4/datatypes.html#Identifier
	Identifier string `json:"identifier" binding:"omitempty"`
	Display    string `json:"display" binding:"omitempty"`
}

type DaVinciExportBody struct {
	Patient              string    `json:"patient" binding:"omitempty"`
	ExportType           string    `json:"exportType" binding:"omitempty"`
	UnderscoreSince      time.Time `json:"_since" binding:"omitempty"`
	UnderscoreUntil      time.Time `json:"_until" binding:"omitempty"`
	UnderscoreType       string    `json:"_type" binding:"omitempty"`
	UnderscoreTypeFilter string    `json:"_typeFilter" binding:"omitempty"`
}

// https://build.fhir.org/ig/HL7/davinci-atr/spec.html#requirements-for-implementation-of-the-davinci-data-export-operation

func DaVinciExport(c *gin.Context) {
	var dveb DaVinciExportBody
	if err := c.ShouldBindJSON(&dveb); err != nil {
		BadRequest(c, err, "invalid json")
		return
	}
	groupId := c.Param("id")
	// preferAsync := false
	// if c.GetHeader("Prefer") != "respond-async" {
	// 	preferAsync = true
	// }

	if dveb.UnderscoreType != "Patient" {
		BadRequest(c, errors.New("invalid export param"), "atr-duck only supports Patient export at this time")
		return
	}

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
	defer mb.Close()

	// Before exporting, we need a snapshot ID. This is what we will tie this export to
	// for the future, and what we would record for this client as having exported at
	// this moment in time. If they retry, they have to retry against this snapshot id.
	// A meta table to track this is necessary. We should hold those mappings of
	// <client, group_id> -> <snapshot_id> until the download of the data is complete,
	// or until 24h have passed, whichever comes first. Attempts to download this
	// <group_id> by a given <client> will not yield a more up-to-date list unless
	// $confirm-attribution-list is issued by the client. (Or, it would be nice if they got a new
	// group id that could be used to maintain the export consistency...)
	snapshotId, expires, err := GetCachedSnapshotId(mb, app, groupId)
	if err != nil {
		ServerError(c, err, "cached snapshot id error")
		return
	}

	_, err = metabase.Exec(mb,
		embedfs.EmbeddedEndpoints.GetOrPanic("export_ndjson"),
		[]embedfs.EmbeddedParam{
			{Name: "snapshotId", Value: snapshotId, Type: embedfs.EmbeddedInt64},
			{Name: "exportDestination",
				Value: path.Join(viper.GetString("export.path"), fmt.Sprintf("%s-%d.ndjson", groupId, snapshotId)),
				Type:  embedfs.EmbeddedInt64,
			},
		})
	if err != nil {
		ServerError(c, err, "could not export ndjson")
		return
	}

	GenericResponse(c, "data exported", types.M{
		"id":         cp.App.AppId,
		"snapshotId": snapshotId,
		"remaining":  int64(time.Until(expires).Seconds()),
	})
}

func GetCachedSnapshotId(M *metabase.Metabase, app types.App, groupId string) (int64, time.Time, error) {
	// Did this client already start a download? Is it in the cache?
	snapKey := fmt.Sprintf("%s-%s", app.AppId, groupId)
	var snapshotId int64
	var expires time.Time
	if snapshotCache.Has(snapKey) {
		// Use that snapshot ID
		item := snapshotCache.Get(snapKey)
		snapshotId = item.Value()
		expires = item.ExpiresAt()
		zap.L().Debug("snapshotId is in cache",
			zap.String("groupId", groupId),
			zap.Int64("snapshotId", snapshotId),
			zap.String("expiresAt", expires.Format(time.RFC3339)))
	} else {
		var err error
		snapshotId, err = GetSnapshotId(M)
		if err != nil {
			return -1, time.Now(), err
		}
		item := snapshotCache.Set(
			snapKey,
			snapshotId,
			ttlcache.DefaultTTL)
		expires = item.ExpiresAt()
		zap.L().Debug("snapshotId being inserted",
			zap.String("groupId", groupId),
			zap.Int64("snapshotId", snapshotId),
			zap.String("expiresAt", expires.Format(time.RFC3339)))
	}
	return snapshotId, expires, nil
}

func GetSnapshotId(M *metabase.Metabase) (int64, error) {
	// https://ducklake.select/docs/stable/duckdb/usage/snapshots
	row := metabase.QueryRow(M,
		embedfs.EmbeddedEndpoints.GetOrPanic("get_snapshot"),
		[]embedfs.EmbeddedParam{})
	if row.Err() != nil {
		return -1, errors.New("could not retrieve snapshot id")
	}
	var snapshot_id int64
	if err := row.Scan(&snapshot_id); err != nil {
		return -1, errors.New("could not scan snapshot id")
	}

	zap.L().Info("snapshot", zap.Int64("snapshot_id", snapshot_id))
	return snapshot_id, nil
}
