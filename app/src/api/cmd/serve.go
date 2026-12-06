package cmd

import (
	"log"
	"os"
	"path"
	"strings"

	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/endpoints"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/base"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/types"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

// serveCmd represents the serve command
var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Serve the ATR Duck API",
	Long: `Serve the ATR Duck API
This takes no parameters; all configuration is provided
via the application's 'config.yaml'.
`,
	Run: serve_cmd,
}

func serve_cmd(cmd *cobra.Command, args []string) {

	// This will panic if we don't have the tools we need.
	err := base.ConfirmEnvVars()
	if err != nil {
		log.Println(err.Error())
		os.Exit(-1)
	}

	defer base.ConfigureLoggers(viper.GetString("zapmode")).Sync()

	// Load the API keys from the environment
	err = base.GetApiKeys()
	zap.L().Info("found API keys", zap.Int("length", len(base.LiveKeys)))
	for _, key := range base.LiveKeys {
		zap.L().Info("key id", zap.String("AppId", key.AppId), zap.String("KeyId", key.KeyId))
	}
	if err != nil {
		zap.L().Error(err.Error())
		os.Exit(-2)
	}

	zap.L().Info("storage path", zap.String("storage.path", viper.GetString("storage.path")))
	zap.L().Info("archive path", zap.String("archive.path", viper.GetString("archive.path")))
	zap.L().Info("lakes", zap.String("csv", viper.GetString("lakes")))
	// Create filesystem paths for lakes
	for _, lake := range strings.Split(viper.GetString("lakes"), ",") {
		os.Mkdir(path.Join(viper.GetString("storage.path"), lake), 0755)
	}

	// FIXME: Need CTRL-C/OS signal handling
	endpoints.Serve(types.ServeParams{
		Mode: viper.GetString("ginmode"),
	})

}

func init() {
	rootCmd.AddCommand(serveCmd)
}
