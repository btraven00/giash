package cmd

import (
	"fmt"

	"giash/pkg/config"

	"github.com/spf13/cobra"
)

var (
	outputFormat string
	validateOnly bool
)

// parseCmd represents the parse command
var parseCmd = &cobra.Command{
	Use:   "parse [config-file]",
	Short: "Parse a viash config.vsh.yaml file",
	Long: `Parse a viash configuration file and display its contents.

The parse command reads a config.vsh.yaml file and outputs a structured
representation of its contents. This helps validate the configuration
and understand the component's setup.

Example:
  giash parse config.vsh.yaml
  giash parse --format=struct config.vsh.yaml
  giash parse --validate-only config.vsh.yaml`,
	Args: cobra.ExactArgs(1),
	RunE: runParse,
}

func init() {
	rootCmd.AddCommand(parseCmd)

	// Add flags for output formatting
	parseCmd.Flags().StringVarP(&outputFormat, "format", "f", "pretty", "Output format (pretty, struct)")
	parseCmd.Flags().BoolVarP(&validateOnly, "validate-only", "v", false, "Only validate the config, don't output contents")
}

func runParse(cmd *cobra.Command, args []string) error {
	configPath := args[0]

	// Create parser and formatter
	parser := config.NewParser()
	formatter := config.NewFormatter()

	// Parse the config file
	cfg, err := parser.ParseFile(configPath)
	if err != nil {
		return fmt.Errorf("failed to parse config file: %w", err)
	}

	// Validate the config
	if err := parser.Validate(cfg); err != nil {
		return fmt.Errorf("config validation failed: %w", err)
	}

	// If validate-only flag is set, just confirm validation
	if validateOnly {
		fmt.Printf("✓ Configuration file '%s' is valid\n", configPath)
		return nil
	}

	// Output the parsed config based on format
	switch outputFormat {
	case "struct":
		fmt.Println(formatter.FormatAsStruct(cfg))
	case "pretty":
		fallthrough
	default:
		fmt.Print(formatter.FormatConfig(cfg))
	}

	return nil
}
