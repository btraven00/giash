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
		sb.WriteString("    Setup Commands:\n")
		for _, cmd := range config.Platforms.Docker.Setup {
			sb.WriteString(fmt.Sprintf("      - %s\n", cmd))
		}
	} else {
		sb.WriteString("    Setup Commands: none\n")
	}

	return sb.String()
}

// FormatAsStruct formats the config as a Go struct representation
func (f *Formatter) FormatAsStruct(config *Config) string {
	return fmt.Sprintf("Config{\n  Functionality: %+v,\n  Platforms: %+v\n}",
		config.Functionality, config.Platforms)
}
