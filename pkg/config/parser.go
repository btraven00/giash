package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Parser handles parsing of viash config files
type Parser struct{}

// NewParser creates a new parser instance
func NewParser() *Parser {
	return &Parser{}
}

// ParseFile reads and parses a viash config file from the given path
func (p *Parser) ParseFile(filePath string) (*Config, error) {
	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil, fmt.Errorf("config file not found: %s", filePath)
	}

	// Read the file
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// Parse YAML
	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}

	return &config, nil
}

// Validate performs basic validation on the parsed config
func (p *Parser) Validate(config *Config) error {
	if config.Functionality.Name == "" {
		return fmt.Errorf("functionality.name is required")
	}

	if config.Functionality.Script == "" {
		return fmt.Errorf("functionality.script is required")
	}

	return nil
}
