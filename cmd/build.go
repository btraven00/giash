package cmd

import (
	"fmt"

	"giash/pkg/config"
	"giash/pkg/docker"

	"github.com/spf13/cobra"
)

var (
	imageName      string
	dockerfilePath string
	dockerfileOnly bool
	pushImage      bool
	verbose        bool
)

// buildCmd represents the build command
var buildCmd = &cobra.Command{
	Use:   "build [config-file]",
	Short: "Build a Docker image from viash configuration",
	Long: `Build a Docker image from a viash configuration file.

The build command generates a Dockerfile from the viash config.vsh.yaml and
optionally builds the Docker image using the Docker daemon.

Examples:
  viash-parser build config.vsh.yaml
  viash-parser build --dockerfile-only config.vsh.yaml
  viash-parser build --name my-component:v1.0 config.vsh.yaml
  viash-parser build --push --name registry/component:latest config.vsh.yaml`,
	Args: cobra.ExactArgs(1),
	RunE: runBuild,
}

func init() {
	rootCmd.AddCommand(buildCmd)

	// Add flags for build options
	buildCmd.Flags().StringVarP(&imageName, "name", "n", "", "Docker image name (default: namespace/component:latest)")
	buildCmd.Flags().StringVar(&dockerfilePath, "dockerfile", "Dockerfile", "Path to write Dockerfile")
	buildCmd.Flags().BoolVar(&dockerfileOnly, "dockerfile-only", false, "Generate Dockerfile only, don't build image")
	buildCmd.Flags().BoolVar(&pushImage, "push", false, "Push image to registry after building")
	buildCmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Verbose output during build")
}

func runBuild(cmd *cobra.Command, args []string) error {
	configPath := args[0]

	// Parse the config file
	parser := config.NewParser()
	cfg, err := parser.ParseFile(configPath)
	if err != nil {
		return fmt.Errorf("failed to parse config file: %w", err)
	}

	// Validate the config
	if err := parser.Validate(cfg); err != nil {
		return fmt.Errorf("config validation failed: %w", err)
	}

	// Create Docker builder
	builder := docker.NewBuilder(cfg)

	// Check Docker daemon if we're building (not just generating Dockerfile)
	if !dockerfileOnly {
		if err := builder.CheckDockerDaemon(); err != nil {
			return fmt.Errorf("Docker check failed: %w", err)
		}
	}

	// Build options
	options := docker.BuildOptions{
		ImageName:      imageName,
		DockerfilePath: dockerfilePath,
		Push:           pushImage,
		DockerfileOnly: dockerfileOnly,
		Verbose:        verbose,
	}

	// Build the image
	if err := builder.Build(options); err != nil {
		return fmt.Errorf("build failed: %w", err)
	}

	return nil
}
