package metabase

import (
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"

	"github.com/spf13/viper"
)

func setupMetabaseEnv(t *testing.T) {
	// Env vars
	os.Setenv("ITSLOG_STORAGE_PATH", t.TempDir())
	os.Setenv("ITSLOG_ARCHIVE_PATH", t.TempDir())
	os.Setenv("ITSLOG_EXPORT_PATH", t.TempDir())
	os.Setenv("ITSLOG_INSTANCE_ID", fmt.Sprintf("THE-INSTANCE-ID-%d", rand.IntN(1000)))
	// Load 'em up
	replacer := strings.NewReplacer(".", "_")
	viper.SetEnvKeyReplacer(replacer)
	viper.SetEnvPrefix("ITSLOG")
	viper.AutomaticEnv()
}
