package endpoints

import (
	"errors"

	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/metabase"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/types"
)

func GetLake(app types.App) (*metabase.Metabase, error) {

	cp := &metabase.LakeParams{
		App: app,
	}
	mb, err := metabase.NewLakeDatabase(cp)
	if err != nil {
		return nil, errors.New("could not init db")
	}
	err = mb.Open(metabase.OpenLake)
	if err != nil {
		return nil, errors.New("could not open db")
	}
	return mb, nil
}
