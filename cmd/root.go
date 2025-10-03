package cmd

import (
	"fmt"
	"os"

	"giash/pkg/config"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var cfgFile string

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "viash-parser [config-file]",
	Short: "A viash config parser written in Go",
	Long: `viash-parser is a command-line tool that parses viash config.vsh.yaml files
and provides structured output of their contents.

This tool helps validate and inspect viash configuration files used for
component development and deployment.

Usage:
  viash-parser config.vsh.yaml           # Parse and display config
  viash-parser parse config.vsh.yaml     # Same as above (explicit)`,
	Args: cobra.MaximumNArgs(1),
	RunE: rootRunE,
}

// rootRunE handles direct file parsing from root command
func rootRunE(cmd *cobra.Command, args []string) error {
	// If no arguments provided, show help
	if len(args) == 0 {
		return cmd.Help()
	}

	// Parse the config file directly
	configPath := args[0]
	parser := config.NewParser()

	cfg, err := parser.ParseFile(configPath)
	if err != nil {
		return fmt.Errorf("failed to parse config file: %w", err)
	}

	if err := parser.Validate(cfg); err != nil {
		return fmt.Errorf("config validation failed: %w", err)
	}

	// Output in struct format as shown in the spec
	fmt.Printf("Functionality: %+v\n", cfg.Functionality)
	fmt.Printf("Platforms: %+v\n", cfg.Platforms)

	return nil
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.giash.yaml)")

	// Cobra also supports local flags, which will only run
	// when this action is called directly.
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

// initConfig reads in config file and ENV variables if set.
func initConfig() {
	if cfgFile != "" {
		// Use config file from the flag.
		viper.SetConfigFile(cfgFile)
	} else {
		// Find home directory.
		home, err := os.UserHomeDir()
		cobra.CheckErr(err)

		// Search config in home directory with name ".giash" (without extension).
		viper.AddConfigPath(home)
		viper.SetConfigType("yaml")
		viper.SetConfigName(".giash")
	}

	viper.AutomaticEnv() // read in environment variables that match

	// If a config file is found, read it in.
	if err := viper.ReadInConfig(); err == nil {
		fmt.Fprintln(os.Stderr, "Using config file:", viper.ConfigFileUsed())
	}
}
