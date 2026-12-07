package metabase

import (
	"database/sql"
	"errors"
	"os"
	"path"
	"regexp"
	"slices"
	"strconv"
	"sync"

	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/embedfs"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/types"
	_ "github.com/duckdb/duckdb-go/v2"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

type Metabase struct {
	config   MetaParams
	Kind     MetaType
	lock     sync.Mutex
	path     string
	filename string
	db       *sql.DB
	tx       *sql.Tx
	location FilesystemLocation
	openMode MetabaseOpenMode
}

const DUCKDB_EXTENSION = "duckdb"
const DUCKLAKE_EXTENSION = "ducklake"

// Open one lake for every org/AppId
// We have to do this because we map catalogs/filesystems
// using the AppId
var GlobalLakes sync.Map
var UsingLocal bool = true

func OpenGlobal(app types.App) (*Metabase, error) {
	// If we call this, we're using a global database map.
	// Therefore, we should never close things.
	UsingLocal = false

	if val, ok := GlobalLakes.Load(app.AppId); ok {
		// Is it in the map? If so, return the Metabase
		zap.L().Debug("duck in the global lake", zap.String("appId", app.AppId))
		m, ok := val.(*Metabase)
		if !ok {
			return nil, errors.New("could not typecast metabase in OpenGlobal")
		}
		return m, nil
	} else {
		var mb *Metabase
		var err error

		cp := &LakeParams{
			App: app,
		}
		mb, err = NewLakeDatabase(cp)
		if err != nil {
			// ServerError(c, err, base.CouldNotInitDB)
			return nil, err
		}
		err = mb.Open(OpenLake)
		if err != nil {
			// ServerError(c, err, base.CouldNotOpenDB)
			return nil, err
		}

		// Store it in the map
		GlobalLakes.Store(app.AppId, mb)
		return mb, nil
	}
}

type SchemaType int

const (
	SchemaInit SchemaType = iota
	SchemaCreate
	AllSchema
)

var created sync.Map

func (M *Metabase) Open(mode MetabaseOpenMode) error {
	switch mode {
	case OpenLake:
		zap.L().Info("opening a ducklake")
		db, err := sql.Open("duckdb", ":memory:")
		if err != nil {
			return errors.New("open: " + err.Error())
		}
		db.SetMaxIdleConns(0)
		if db == nil {
			return errors.New("database is nil")
		}
		M.db = db

		appId := M.config.GetApp().AppId
		catalog := viper.GetString("postgres.catalog")
		params := []embedfs.EmbeddedParam{
			{Name: "pgUser", Value: viper.GetString("postgres.user"), Type: embedfs.EmbeddedString},
			{Name: "pgPassword", Value: viper.GetString("postgres.password"), Type: embedfs.EmbeddedString},
			{Name: "pgHost", Value: viper.GetString("postgres.host"), Type: embedfs.EmbeddedString},
			{Name: "pgCatalog", Value: catalog, Type: embedfs.EmbeddedString},
			{Name: "appId", Value: appId, Type: embedfs.EmbeddedString},
			{Name: "dataPath", Value: path.Join(viper.GetString("storage.path"), appId), Type: embedfs.EmbeddedString},
			{Name: "duckTemp", Value: path.Join(viper.GetString("duck.temp"), appId), Type: embedfs.EmbeddedString},
			{Name: "duckHome", Value: path.Join(viper.GetString("duck.home"), appId), Type: embedfs.EmbeddedString},
		}
		if _, ok := created.Load(appId); !ok {
			// FIXME: magic integers
			// Determines which schemas to load
			err = loadSchemas(M, params, 0, 1000)
			zap.L().Info("created table schemas", zap.String("appId", appId), zap.String("catalog", catalog))
		} else {
			// If we already created the tables, then we only need to
			// make sure the connection to the lake is ready.
			err = loadSchemas(M, params, 0, 299)
		}
		if err != nil {
			return err
		}
		created.Store(appId, true)
		return nil
	default:
		return errors.New("unknown open mode")
	}
}

func loadSchemas(M *Metabase, params []embedfs.EmbeddedParam, start, end int) error {
	// Create the tables.
	schemas := embedfs.EmbeddedSchema.ListFiles()
	slices.Sort(schemas)
	zap.L().Debug("all schemas", zap.Any("schemas", schemas))
	for _, schema := range schemas {
		re := regexp.MustCompile(`^(?P<schemaIndex>\d{3})-.*`)
		matches := re.FindStringSubmatch(schema)
		schemaIndexIdx := re.SubexpIndex("schemaIndex")
		if schemaIndexIdx >= 0 {
			numStr := matches[schemaIndexIdx]
			schemaNumber, err := strconv.Atoi(numStr)
			if err != nil {
				return err
			}
			if schemaNumber >= start && schemaNumber <= end {
				zap.L().Debug("loading schema", zap.String("schema", schema))
				_, err = M.Exec(embedfs.EmbeddedSchema.Files[schema], params)
				if err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (M *Metabase) Close() error {
	if UsingLocal {
		if M.GetDB() != nil {
			err := M.GetDB().Close()
			if err != nil {
				return err
			}
			zap.L().Info("database closed via Close()")
		} else {
			zap.L().Debug("not closing, DB was nil")
		}
		return nil
	}
	return nil
}

///////////////////////////////////////////////////////////////////////////
///////////////////////////////////////////////////////////////////////////
// METABASE
///////////////////////////////////////////////////////////////////////////
///////////////////////////////////////////////////////////////////////////

func getPath(kind MetaType) string {
	p := "BAD_PATH"
	switch kind {
	case Lake:
		p = ":memory:"
	case Memory:
		p = ":memory:"
	default:
		panic("cannot get path for invalid MetaType")
	}
	return p
}

func NewMetabase(kind MetaType, filename string) (*Metabase, error) {
	return &Metabase{
		Kind:     kind,
		db:       nil,
		tx:       nil,
		path:     getPath(kind),
		filename: filename,
	}, nil
}

func NewMemDatabase() (*Metabase, error) {
	return &Metabase{
		Kind:     Memory,
		db:       nil,
		tx:       nil,
		path:     getPath(Memory),
		filename: ":memory:",
	}, nil
}

func NewLakeDatabase(config MetaParams) (*Metabase, error) {
	return &Metabase{
		Kind:   Lake,
		db:     nil,
		tx:     nil,
		path:   getPath(Lake),
		config: config,
	}, nil
}

func (M *Metabase) GetDB() *sql.DB {
	return M.db
}

func (M *Metabase) FullFilename() string {
	switch M.Kind {
	case Lake:
		return ":memory:"
	case Memory:
		return ":memory:"
	default:
		panic("cannot get filename of unknown MetabaseKind")
	}

}

func (M *Metabase) CheckExists() bool {
	full := M.FullFilename()
	_, err := os.Stat(full)
	// If we don't get an error, the file exists.
	if err == nil {
		return true
	} else if errors.Is(err, os.ErrNotExist) {
		return false
	} else {
		// Other errors could have occurred; for example,
		// there could be a disk error. Instead of handling everything,
		// we'll log the error, and indicate we cannot find the file.
		zap.L().Info("unknown error; file effectively does not exist",
			zap.Error(err))
		return false
	}
}

func (M *Metabase) Lock(loc string) {
	if UsingLocal {
		zap.L().Debug("== LOCK ==",
			zap.String("location", loc),
			zap.String("db", M.FullFilename()))
		M.lock.Lock()
	}
}

func (M *Metabase) Unlock(loc string) {
	if UsingLocal {
		zap.L().Debug("== UNLOCK ==",
			zap.String("location", loc),
			zap.String("db", M.FullFilename()))
		M.lock.Unlock()
	}
}

func (M *Metabase) Flush() error {
	if M.GetDB() != nil {
		// This flushes any outstanding actions/transactions on the DuckDB.
		// Good to do before closing the file or doing any operations on the DB file itself.
		_, err := M.GetDB().Exec("CHECKPOINT;")
		if err != nil {
			return err
		}
	}
	return nil
}

// func (M *Metabase) Delete() error {
// 	M.Close()
// 	err := os.Remove(M.FullFilename())
// 	if err != nil {
// 		zap.L().Error("could not delete",
// 			zap.String("filename", M.FullFilename()))
// 		return err
// 	}

// 	if M.CheckExists() {
// 		return errors.New("failed to delete database")
// 	}

// 	return nil
// }
