package metabase

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"time"

	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/types"
	"github.com/spf13/viper"
)

type EventsRow struct {
	Id       int64
	Inserted time.Time
	KeyId    string
	Cluster  sql.NullString
	Tags     any
	Data     any
}

type MetaType int

const (
	Instance MetaType = iota
	Memory
	Lake
)

type MetaParams interface {
	GetApp() types.App
	Validate() error
	Glob() string
}

type LakeParams struct {
	App types.App
}

func (p *LakeParams) Validate() error {
	return nil
}

func (p *LakeParams) Glob() string {
	return filepath.Join(viper.GetString("storage.path"), fmt.Sprintf("%s_snap_*.%s",
		p.App.AppId,
		DUCKDB_EXTENSION))
}

func (p *LakeParams) GetApp() types.App {
	return p.App
}

// Instance
type InstanceParams struct {
	App        types.App
	instanceId string
	YYYYMMDD   string
}

func (p *InstanceParams) Validate() error {
	return types.IsValidYYYYMMDD(p.YYYYMMDD)
}

func (p *InstanceParams) Glob() string {
	panic("instances are not globbed in their construction")
}

func (p *InstanceParams) GetApp() types.App {
	return p.App
}
