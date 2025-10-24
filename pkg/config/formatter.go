package config

import (
	"fmt"
	"strings"
)

// Formatter handles formatting of parsed config data for output
type Formatter struct{}

// NewFormatter creates a new formatter instance
func NewFormatter() *Formatter {
	return &Formatter{}
}

// FormatConfig formats the parsed config into a human-readable string
func (f *Formatter) FormatConfig(config *Config) string {
	var sb strings.Builder

	sb.WriteString("=== Viash Configuration ===\n\n")

	// Format Functionality section
	sb.WriteString("Functionality:\n")
	sb.WriteString(fmt.Sprintf("  Name: %s\n", config.Functionality.Name))
	sb.WriteString(fmt.Sprintf("  Namespace: %s\n", config.Functionality.Namespace))
	sb.WriteString(fmt.Sprintf("  Description: %s\n", config.Functionality.Description))
	sb.WriteString(fmt.Sprintf("  Script: %s\n", config.Functionality.Script))

	if len(config.Functionality.Args) > 0 {
		sb.WriteString("  Arguments:\n")
		for _, arg := range config.Functionality.Args {
			sb.WriteString(fmt.Sprintf("    - %s\n", arg.Name))
		}
	} else {
		sb.WriteString("  Arguments: none\n")
	}

	sb.WriteString("\n")

	// Format Platforms section
	sb.WriteString("Platforms:\n")
	sb.WriteString("  Docker:\n")
	sb.WriteString(fmt.Sprintf("    Image: %s\n", config.Platforms.Docker.Image))

	if len(config.Platforms.Docker.Setup) > 0 {
		sb.WriteString("    Setup Blocks:\n")
		for _, setupBlock := range config.Platforms.Docker.Setup {
			f.formatSetupBlock(&sb, setupBlock)
		}
	} else {
		sb.WriteString("    Setup Blocks: none\n")
	}

	return sb.String()
}

// formatSetupBlock formats a single setup block
func (f *Formatter) formatSetupBlock(sb *strings.Builder, setup SetupBlock) {
	sb.WriteString(fmt.Sprintf("      - Type: %s\n", setup.Type))

	// Common packages field
	if len(setup.Packages) > 0 {
		sb.WriteString("        Packages:\n")
		for _, pkg := range setup.Packages {
			sb.WriteString(fmt.Sprintf("          - %s\n", pkg))
		}
	}

	// R-specific fields
	if len(setup.Cran) > 0 {
		sb.WriteString("        CRAN packages:\n")
		for _, pkg := range setup.Cran {
			sb.WriteString(fmt.Sprintf("          - %s\n", pkg))
		}
	}

	if len(setup.Bioc) > 0 {
		sb.WriteString("        Bioconductor packages:\n")
		for _, pkg := range setup.Bioc {
			sb.WriteString(fmt.Sprintf("          - %s\n", pkg))
		}
	}

	if len(setup.GitHub) > 0 {
		sb.WriteString("        GitHub packages:\n")
		for _, pkg := range setup.GitHub {
			sb.WriteString(fmt.Sprintf("          - %s\n", pkg))
		}
	}

	if len(setup.GitLab) > 0 {
		sb.WriteString("        GitLab packages:\n")
		for _, pkg := range setup.GitLab {
			sb.WriteString(fmt.Sprintf("          - %s\n", pkg))
		}
	}

	// Docker-specific fields
	if setup.Run != "" {
		sb.WriteString("        Run commands:\n")
		runLines := strings.Split(strings.TrimSpace(setup.Run), "\n")
		for _, line := range runLines {
			if strings.TrimSpace(line) != "" {
				sb.WriteString(fmt.Sprintf("          %s\n", strings.TrimSpace(line)))
			}
		}
	}

	if len(setup.Env) > 0 {
		sb.WriteString("        Environment:\n")
		for _, env := range setup.Env {
			sb.WriteString(fmt.Sprintf("          - %s\n", env))
		}
	}

	// Native script
	if setup.Script != "" && setup.Type == "native" {
		sb.WriteString("        Script:\n")
		scriptLines := strings.Split(strings.TrimSpace(setup.Script), "\n")
		for _, line := range scriptLines {
			if strings.TrimSpace(line) != "" {
				sb.WriteString(fmt.Sprintf("          %s\n", strings.TrimSpace(line)))
			}
		}
	}

	// R script
	if setup.Script != "" && setup.Type == "r" {
		sb.WriteString("        R Script:\n")
		scriptLines := strings.Split(strings.TrimSpace(setup.Script), "\n")
		for _, line := range scriptLines {
			if strings.TrimSpace(line) != "" {
				sb.WriteString(fmt.Sprintf("          %s\n", strings.TrimSpace(line)))
			}
		}
	}
}

// FormatAsStruct formats the config as a Go struct representation
func (f *Formatter) FormatAsStruct(config *Config) string {
	return fmt.Sprintf("Config{\n  Functionality: %+v,\n  Platforms: %+v\n}",
		config.Functionality, config.Platforms)
}
