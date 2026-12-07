package endpoints

import (
	"sync"

	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/constants"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/embedfs"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/metabase"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/types"
)

var checkpoints sync.Map

func Checkpoint(app types.App, mb *metabase.Metabase) error {
	// Checkpoint periodically for each catalog
	v, ok := checkpoints.Load(app.AppId)
	if !ok {
		// If it isn't in the map, add it
		checkpoints.Store(app.AppId, int64(1))
	} else {
		// If it is in the map, increment it
		iv, ok := v.(int64)
		if ok {
			checkpoints.Store(app.AppId, iv+1)
		} else {
			checkpoints.Store(app.AppId, int64(v.(int)+1))
		}

	}
	// If it is more than our checkpoint count, run the checkpoint.
	if v, _ := checkpoints.Load(app.AppId); v.(int64) >= constants.CHECKPOINT_COUNT {
		_, err := mb.Exec(embedfs.EmbeddedEndpoints.GetOrPanic("checkpoint"),
			[]embedfs.EmbeddedParam{
				{Name: "appId", Value: app.AppId, Type: embedfs.EmbeddedString},
			})
		if err != nil {
			return err
		}
		checkpoints.Store(app.AppId, int64(0))
	}
	return nil
}
