package metabase

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"regexp"
	"slices"
	"sync"

	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/embedfs"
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
	Context  context.Context
	db       *sql.DB
	tx       *sql.Tx
	location FilesystemLocation
	openMode MetabaseOpenMode
}

const DUCKDB_EXTENSION = "duckdb"
const DUCKLAKE_EXTENSION = "ducklake"

///////////////////////////////////////////////////////////////////////////
///////////////////////////////////////////////////////////////////////////
// METABASE
///////////////////////////////////////////////////////////////////////////
///////////////////////////////////////////////////////////////////////////

func getPath(kind MetaType) string {
	p := "BAD_PATH"
	switch kind {
	case Lake:
		// p = viper.GetString("storage.path")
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
		Context:  context.Background(),
		db:       nil,
		tx:       nil,
		path:     getPath(kind),
		filename: filename,
	}, nil
}

func NewMemDatabase() (*Metabase, error) {

	return &Metabase{
		Kind:     Memory,
		Context:  context.Background(),
		db:       nil,
		tx:       nil,
		path:     getPath(Memory),
		filename: ":memory:",
	}, nil
}

func NewLakeDatabase(config MetaParams) (*Metabase, error) {
	//config.(*OpenParams).UUID = uuid.NewV4().String()
	return &Metabase{
		Kind:    Lake,
		Context: context.Background(),
		db:      nil,
		tx:      nil,
		path:    getPath(Lake),
		config:  config,
	}, nil
}

func NewInstanceDatabase(config MetaParams) (*Metabase, error) {
	config.(*InstanceParams).instanceId = viper.GetString("instance.id")
	return &Metabase{
		Kind:    Instance,
		Context: context.Background(),
		db:      nil,
		tx:      nil,
		path:    getPath(Instance),
		config:  config,
	}, nil
}

func (M *Metabase) GetDB() *sql.DB {
	return M.db
}

func (M *Metabase) GetContext() context.Context {
	return M.Context
}

func (M *Metabase) ContextDone() {
	M.Context.Done()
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
	zap.L().Debug("== LOCK ==",
		zap.String("location", loc),
		zap.String("db", M.FullFilename()))
	M.lock.Lock()
}

func (M *Metabase) Unlock(loc string) {
	zap.L().Debug("== UNLOCK ==",
		zap.String("location", loc),
		zap.String("db", M.FullFilename()))
	M.lock.Unlock()
}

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
		err = loadSchemas(M, []embedfs.EmbeddedParam{})
		if err != nil {
			return err
		}
		return nil
	default:
		return errors.New("unknown open mode")
	}
}

func loadSchemas(M *Metabase, params []embedfs.EmbeddedParam) error {
	// Create the tables.
	schemas := embedfs.EmbeddedSchema.ListFiles()
	slices.Sort(schemas)
	zap.L().Debug("all schemas", zap.Any("schemas", schemas))
	for _, schema := range schemas {
		matched, err := regexp.MatchString(`^\d{2}.*`, schema)
		if matched {
			zap.L().Debug("loading schema", zap.String("schema", schema))
			_, err = Exec(M, embedfs.EmbeddedSchema.Files[schema], params)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func (M *Metabase) Close() error {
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

func (M *Metabase) Delete() error {
	M.Close()
	err := os.Remove(M.FullFilename())
	if err != nil {
		zap.L().Error("could not delete",
			zap.String("filename", M.FullFilename()))
		return err
	}

	if M.CheckExists() {
		return errors.New("failed to delete database")
	}

	return nil
}
