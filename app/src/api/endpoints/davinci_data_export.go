package endpoints

import (
	"errors"
	"fmt"
	"path"
	"time"
	"uuid"

	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/base"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/constants"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/embedfs"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/metabase"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/types"
	"github.com/gin-gonic/gin"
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
		BadRequest(c, err, base.InvalidJson)
		return
	}
	groupId := c.Param("id")
	if c.GetHeader("Prefer") != "respond-async" {
		BadRequest(c, errors.New("missing header"), base.RequireAsyncHeader)
		return
	}

	if dveb.UnderscoreType != "Patient" {
		BadRequest(c, errors.New("invalid export param"), base.OnlyPatientExport)
		return
	}

	app := types.App{
		AppId: base.GetOrPanic(c, constants.ITSLOG_APPID),
		KeyId: base.GetOrPanic(c, constants.ITSLOG_KEYID),
	}
	mb, err, errMsg := Boilerplate(app)
	if err != nil {
		ServerError(c, err, errMsg)
	}
	defer mb.Close()

	// Before exporting, we need a snapshot ID. This is what we will tie this export to
	// for the future, and what we would record for this client as having exported at
	// this moment in time.
	snapshotId, err := GetSnapshotId(mb)
	if err != nil {
		ServerError(c, err, base.CachedSnapshotIdError)
		return
	}

	// We might break this out into a worker; either way, it will be async.
	jobId := uuid.NewV4()
	go LaunchJob(app, snapshotId, groupId, jobId.String())

	GenericResponse(c, "job launched", types.M{
		"id":         app.AppId,
		"snapshotId": snapshotId,
		"jobId":      jobId.String(),
	})
}

func LaunchJob(app types.App, snapshotId int64, groupId string, jobId string) {
	mb, err, errMsg := Boilerplate(app)
	if err != nil {
		zap.L().Error("could not get db for job launch",
			zap.Any("error msg", errMsg),
			zap.Error(err))
		return
	}
	_, err = mb.Exec(
		embedfs.EmbeddedEndpoints.GetOrPanic("export_ndjson"),
		[]embedfs.EmbeddedParam{
			{Name: "appId", Value: app.AppId, Type: embedfs.EmbeddedString},
			{Name: "keyId", Value: app.KeyId, Type: embedfs.EmbeddedString},
			{Name: "groupId",
				Value: groupId,
				Type:  embedfs.EmbeddedString,
			},
			{Name: "snapshotId", Value: snapshotId, Type: embedfs.EmbeddedInt64},
			{Name: "_exportDestination",
				Value: path.Join(viper.GetString("export.path"), fmt.Sprintf("%s_%s_%d.ndjson", groupId, jobId, snapshotId)),
				Type:  embedfs.EmbeddedInt64,
			},
		})
	if err != nil {
		zap.L().Info("job failed to export", zap.Error(err))
		return
	}

	// Update the jobs table
	_, err = mb.Exec(
		embedfs.EmbeddedEndpoints.GetOrPanic("job_start"),
		[]embedfs.EmbeddedParam{
			{Name: "keyId", Value: app.KeyId, Type: embedfs.EmbeddedString},
			{Name: "appId", Value: app.AppId, Type: embedfs.EmbeddedString},
			{Name: "groupId",
				Value: groupId,
				Type:  embedfs.EmbeddedString,
			},
			{Name: "jobId",
				Value: jobId,
				Type:  embedfs.EmbeddedString,
			},
			{Name: "groupVersion", Value: snapshotId, Type: embedfs.EmbeddedInt64},
		})
	if err != nil {
		zap.L().Info("failed to record job start",
			zap.String("groupId", groupId),
			zap.String("jobId", jobId),
			zap.Error(err))
	}

	// Simulate it being done in 10 seconds
	go func() {
		time.Sleep(constants.JOB_SIMULATION_TIME * time.Second)
		mb, err, errMsg := Boilerplate(app)
		if err != nil {
			zap.L().Error("could not get db for job complete",
				zap.Any("error msg", errMsg),
				zap.Error(err))
			return
		}
		zap.L().Debug("job complete",
			zap.String("groupId", groupId),
			zap.String("jobId", jobId))
		_, err = mb.Exec(
			embedfs.EmbeddedEndpoints.GetOrPanic("job_complete"),
			[]embedfs.EmbeddedParam{
				{Name: "appId", Value: app.AppId, Type: embedfs.EmbeddedString},
				{Name: "keyId", Value: app.KeyId, Type: embedfs.EmbeddedString},
				{Name: "groupId",
					Value: groupId,
					Type:  embedfs.EmbeddedString,
				},
				{Name: "jobId",
					Value: jobId,
					Type:  embedfs.EmbeddedString,
				},
			})
		zap.L().Info("failed to record job complete",
			zap.String("groupId", groupId),
			zap.String("jobId", jobId))
	}()
}

func GetSnapshotId(M *metabase.Metabase) (int64, error) {
	// https://ducklake.select/docs/stable/duckdb/usage/snapshots
	row := M.QueryRow(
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

// func GetCachedSnapshotId(M *metabase.Metabase, app types.App, groupId string) (int64, time.Time, error) {
// 	// Did this client already start a download? Is it in the cache?
// 	snapKey := fmt.Sprintf("%s-%s", app.AppId, groupId)
// 	var snapshotId int64
// 	var expires time.Time
// 	if snapshotCache.Has(snapKey) {
// 		// Use that snapshot ID
// 		item := snapshotCache.Get(snapKey)
// 		snapshotId = item.Value()
// 		expires = item.ExpiresAt()
// 		zap.L().Debug("snapshotId is in cache",
// 			zap.String("groupId", groupId),
// 			zap.Int64("snapshotId", snapshotId),
// 			zap.String("expiresAt", expires.Format(time.RFC3339)))
// 	} else {
// 		var err error
// 		snapshotId, err = GetSnapshotId(M)
// 		if err != nil {
// 			return -1, time.Now(), err
// 		}
// 		item := snapshotCache.Set(
// 			snapKey,
// 			snapshotId,
// 			ttlcache.DefaultTTL)
// 		expires = item.ExpiresAt()
// 		zap.L().Debug("snapshotId being inserted",
// 			zap.String("groupId", groupId),
// 			zap.Int64("snapshotId", snapshotId),
// 		//zap.String("expiresAt", expires.Format(time.RFC3339))
// 		)
// 	}
// 	return snapshotId, expires, nil
// }
