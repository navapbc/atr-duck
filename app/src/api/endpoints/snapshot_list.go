package endpoints

import (
	"fmt"
	"strings"
	"uuid"

	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/base"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/consolidate"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/constants"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/metabase"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/types"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type SnapshotListBody struct {
	UUID string `json:"uuid" binding:"required"`
}

func SnapshotList(c *gin.Context) {
	var amb SnapshotListBody
	if err := c.ShouldBindJSON(&amb); err != nil {
		BadRequest(c, err, "invalid json")
		return
	}

	// We need the AppId and KeyId, which the middleware attached
	app := types.App{
		AppId: base.GetOrPanic(c, constants.ITSLOG_APPID),
		KeyId: base.GetOrPanic(c, constants.ITSLOG_KEYID),
	}

	inMem, err := consolidate.GetInMemoryDB()
	if err != nil {
		return
	}
	defer inMem.Close()

	// Open an existing DB
	cp := &metabase.OpenParams{
		App:  app,
		UUID: amb.UUID,
	}
	mb, err := metabase.NewOpenDatabase(cp)
	if err != nil {
		ServerError(c, err, "could not init db")
		return
	}
	err = mb.Open(metabase.OpenExistingOnly)
	if err != nil {
		ServerError(c, err, "could not open db")
		return
	}
	defer mb.Close()

	// Destination
	new_uuid := uuid.NewV4().String()
	sp := &metabase.SnapParams{
		App:  app,
		UUID: new_uuid,
	}
	sb, err := metabase.NewSnapDatabase(sp)
	if err != nil {
		ServerError(c, err, "could not init db")
		return
	}
	err = sb.Open(metabase.CreateNew)
	if err != nil {
		ServerError(c, err, "could not open db")
		return
	}
	defer sb.Close()

	zap.L().Info("snap", zap.String("full", sb.FullFilename()))
	snap(mb, sb)

	GenericResponse(c, "snapshot created", sp.UUID)
}

func snap(source *metabase.Metabase, dest *metabase.Metabase) error {

	// Get an in-memory database to attach things to.
	inMem, err := consolidate.GetInMemoryDB()
	if err != nil {
		return err
	}
	defer inMem.Close()

	// Attach the destination
	attachDestinationQ := fmt.Sprintf(`ATTACH '%s' AS destination`,
		dest.FullFilename())
	_, err = inMem.Exec(attachDestinationQ)
	if err != nil {
		return err
	}

	var allTables = []struct {
		table   string
		columns string
		insert  string
	}{
		{"attribution", "inserted, key_id, bene_sk",
			`INSERT INTO destination.{{table}} ({{columns}}) 
			 SELECT {{columns}} FROM read_duckdb('{{glob}}', table_name='{{table}}')`},
	}
	// Normally, string interpolation in a query is *very, very bad*.
	// Here, these are values that we control. The user does not. Hence, we'll
	// build the query to copy from the globbed database into the destination.
	for _, tt := range allTables {
		replacer := strings.NewReplacer(
			"{{table}}", tt.table,
			"{{columns}}", tt.columns,
			"{{glob}}", source.FullFilename(),
		)

		copyQ := replacer.Replace(tt.insert)
		zap.L().Info("snap query", zap.String("q", copyQ))

		// Copy the table.
		_, err = inMem.Exec(copyQ)
		if err != nil {
			return err
		}
	}
	return nil
}
