package cmd

import (
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// rootCmd represents the base command when called without any subcommands
var (
	rootCmd = &cobra.Command{
		Use:   "atr-duck",
		Short: "An attribution duck",
		Long:  `A light DaVinci ATR API on DuckLake`,
	}
)

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	replacer := strings.NewReplacer(".", "_")
	viper.SetEnvKeyReplacer(replacer)
	// Everything we want in the env for Viper
	// must be prefixed with ATRLAKE_
	viper.SetEnvPrefix("ATRDUCK")
	viper.AutomaticEnv()
}
