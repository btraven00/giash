package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParser_ParseFile(t *testing.T) {
	parser := NewParser()

	// Create a temporary test file
	tempDir := t.TempDir()
	configFile := filepath.Join(tempDir, "test_config.yaml")

	validYAML := `functionality:
  name: test_component
  namespace: test_namespace
  description: Test description
  script: test.py
  args:
    - name: input
    - name: output

platforms:
  docker:
    image: python:3.9
    setup:
      - type: python
        packages:
          - pandas
          - numpy
`

	err := os.WriteFile(configFile, []byte(validYAML), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Test successful parsing
	config, err := parser.ParseFile(configFile)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// Verify parsed data
	if config.Functionality.Name != "test_component" {
		t.Errorf("Expected name 'test_component', got '%s'", config.Functionality.Name)
	}

	if config.Functionality.Namespace != "test_namespace" {
		t.Errorf("Expected namespace 'test_namespace', got '%s'", config.Functionality.Namespace)
	}

	if config.Functionality.Script != "test.py" {
		t.Errorf("Expected script 'test.py', got '%s'", config.Functionality.Script)
	}

	if len(config.Functionality.Args) != 2 {
		t.Errorf("Expected 2 args, got %d", len(config.Functionality.Args))
	}

	if config.Platforms.Docker.Image != "python:3.9" {
		t.Errorf("Expected docker image 'python:3.9', got '%s'", config.Platforms.Docker.Image)
	}

	if len(config.Platforms.Docker.Setup) != 1 {
		t.Errorf("Expected 1 setup block, got %d", len(config.Platforms.Docker.Setup))
	}

	if config.Platforms.Docker.Setup[0].Type != "python" {
		t.Errorf("Expected setup type 'python', got '%s'", config.Platforms.Docker.Setup[0].Type)
	}

	if len(config.Platforms.Docker.Setup[0].Packages) != 2 {
		t.Errorf("Expected 2 packages, got %d", len(config.Platforms.Docker.Setup[0].Packages))
	}
}

func TestParser_ParseFile_FileNotFound(t *testing.T) {
	parser := NewParser()

	_, err := parser.ParseFile("nonexistent.yaml")
	if err == nil {
		t.Fatal("Expected error for nonexistent file, got nil")
	}

	expectedMsg := "config file not found: nonexistent.yaml"
	if !strings.Contains(err.Error(), expectedMsg) {
		t.Errorf("Expected error containing '%s', got: %v", expectedMsg, err)
	}
}

func TestParser_ParseFile_InvalidYAML(t *testing.T) {
	parser := NewParser()

	// Create a temporary test file with invalid YAML
	tempDir := t.TempDir()
	configFile := filepath.Join(tempDir, "invalid.yaml")

	invalidYAML := `functionality:
  name: test
  invalid_syntax: [
    - unclosed bracket
`

	err := os.WriteFile(configFile, []byte(invalidYAML), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	_, err = parser.ParseFile(configFile)
	if err == nil {
		t.Fatal("Expected error for invalid YAML, got nil")
	}
}

func TestParser_Validate(t *testing.T) {
	parser := NewParser()

	tests := []struct {
		name        string
		config      Config
		expectError bool
		errorMsg    string
	}{
		{
			name: "valid config",
			config: Config{
				Functionality: Functionality{
					Name:   "test_component",
					Script: "test.py",
				},
			},
			expectError: false,
		},
		{
			name: "missing name",
			config: Config{
				Functionality: Functionality{
					Script: "test.py",
				},
			},
			expectError: true,
			errorMsg:    "functionality.name is required",
		},
		{
			name: "missing script",
			config: Config{
				Functionality: Functionality{
					Name: "test_component",
				},
			},
			expectError: true,
			errorMsg:    "functionality.script is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := parser.Validate(&tt.config)

			if tt.expectError {
				if err == nil {
					t.Fatal("Expected error, got nil")
				}
				if err.Error() != tt.errorMsg {
					t.Errorf("Expected error message '%s', got '%s'", tt.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error, got: %v", err)
				}
			}
		})
	}
}

func TestParser_ParseFile_EmptyFields(t *testing.T) {
	parser := NewParser()

	// Create a temporary test file with minimal valid YAML
	tempDir := t.TempDir()
	configFile := filepath.Join(tempDir, "minimal.yaml")

	minimalYAML := `functionality:
  name: minimal_component
  script: minimal.py
  namespace: ""
  description: ""
  args: []

platforms:
  docker:
    image: ""
    setup: []
`

	err := os.WriteFile(configFile, []byte(minimalYAML), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	config, err := parser.ParseFile(configFile)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// Verify minimal config is parsed correctly
	if config.Functionality.Name != "minimal_component" {
		t.Errorf("Expected name 'minimal_component', got '%s'", config.Functionality.Name)
	}

	if config.Functionality.Namespace != "" {
		t.Errorf("Expected empty namespace, got '%s'", config.Functionality.Namespace)
	}

	if len(config.Functionality.Args) != 0 {
		t.Errorf("Expected 0 args, got %d", len(config.Functionality.Args))
	}

	if len(config.Platforms.Docker.Setup) != 0 {
		t.Errorf("Expected 0 setup commands, got %d", len(config.Platforms.Docker.Setup))
	}
}
