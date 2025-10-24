package config

import (
	"strings"
	"testing"
)

func TestFormatter_FormatConfig(t *testing.T) {
	formatter := NewFormatter()

	config := &Config{
		Functionality: Functionality{
			Name:        "test_component",
			Namespace:   "test_namespace",
			Description: "A test component for unit testing",
			Script:      "test_script.py",
			Args: []Arg{
				{Name: "input"},
				{Name: "output"},
				{Name: "verbose"},
			},
		},
		Platforms: Platforms{
			Docker: Docker{
				Image: "python:3.10",
				Setup: []SetupBlock{
					{Type: "python", Packages: []string{"pandas", "numpy"}},
					{Type: "apt", Packages: []string{"curl"}},
				},
			},
		},
	}

	result := formatter.FormatConfig(config)

	// Check that all expected content is present
	expectedStrings := []string{
		"=== Viash Configuration ===",
		"Functionality:",
		"Name: test_component",
		"Namespace: test_namespace",
		"Description: A test component for unit testing",
		"Script: test_script.py",
		"Arguments:",
		"- input",
		"- output",
		"- verbose",
		"Platforms:",
		"Docker:",
		"Image: python:3.10",
		"Setup Blocks:",
		"Type: python",
		"- pandas",
		"- numpy",
		"Type: apt",
		"- curl",
	}

	for _, expected := range expectedStrings {
		if !strings.Contains(result, expected) {
			t.Errorf("Expected output to contain '%s', but it didn't.\nActual output:\n%s", expected, result)
		}
	}
}

func TestFormatter_FormatConfig_NoArgs(t *testing.T) {
	formatter := NewFormatter()

	config := &Config{
		Functionality: Functionality{
			Name:        "no_args_component",
			Namespace:   "test",
			Description: "Component with no arguments",
			Script:      "script.py",
			Args:        []Arg{}, // Empty args
		},
		Platforms: Platforms{
			Docker: Docker{
				Image: "python:3.9",
				Setup: []SetupBlock{},
			},
		},
	}

	result := formatter.FormatConfig(config)

	// Check that "Arguments: none" appears
	if !strings.Contains(result, "Arguments: none") {
		t.Errorf("Expected 'Arguments: none' for empty args, got:\n%s", result)
	}

	// Check that "Setup Blocks: none" appears
	if !strings.Contains(result, "Setup Blocks: none") {
		t.Errorf("Expected 'Setup Blocks: none' for empty setup, got:\n%s", result)
	}
}

func TestFormatter_FormatConfig_EmptyStrings(t *testing.T) {
	formatter := NewFormatter()

	config := &Config{
		Functionality: Functionality{
			Name:        "empty_fields_component",
			Namespace:   "",
			Description: "",
			Script:      "script.py",
			Args:        nil,
		},
		Platforms: Platforms{
			Docker: Docker{
				Image: "",
				Setup: nil,
			},
		},
	}

	result := formatter.FormatConfig(config)

	// Check that empty fields are handled properly
	expectedStrings := []string{
		"Name: empty_fields_component",
		"Namespace: ",
		"Description: ",
		"Script: script.py",
		"Arguments: none",
		"Image: ",
		"Setup Blocks: none",
	}

	for _, expected := range expectedStrings {
		if !strings.Contains(result, expected) {
			t.Errorf("Expected output to contain '%s', but it didn't.\nActual output:\n%s", expected, result)
		}
	}
}

func TestFormatter_FormatAsStruct(t *testing.T) {
	formatter := NewFormatter()

	config := &Config{
		Functionality: Functionality{
			Name:      "struct_test",
			Namespace: "test_ns",
			Script:    "test.py",
			Args: []Arg{
				{Name: "arg1"},
				{Name: "arg2"},
			},
		},
		Platforms: Platforms{
			Docker: Docker{
				Image: "python:3.8",
				Setup: []SetupBlock{
					{Type: "python", Packages: []string{"requests"}},
				},
			},
		},
	}

	result := formatter.FormatAsStruct(config)

	// Check that the struct format contains expected elements
	expectedStrings := []string{
		"Config{",
		"Functionality:",
		"Name:struct_test",
		"Namespace:test_ns",
		"Script:test.py",
		"Args:[{Name:arg1} {Name:arg2}]",
		"Platforms:",
		"Docker:{Image:python:3.8",
		"}",
	}

	for _, expected := range expectedStrings {
		if !strings.Contains(result, expected) {
			t.Errorf("Expected struct output to contain '%s', but it didn't.\nActual output:\n%s", expected, result)
		}
	}
}

func TestFormatter_FormatAsStruct_EmptyData(t *testing.T) {
	formatter := NewFormatter()

	config := &Config{
		Functionality: Functionality{
			Name:   "empty_struct_test",
			Script: "empty.py",
		},
		Platforms: Platforms{
			Docker: Docker{},
		},
	}

	result := formatter.FormatAsStruct(config)

	// Should still contain the basic structure
	if !strings.Contains(result, "Config{") {
		t.Errorf("Expected struct output to contain 'Config{', got:\n%s", result)
	}

	if !strings.Contains(result, "Name:empty_struct_test") {
		t.Errorf("Expected struct output to contain 'Name:empty_struct_test', got:\n%s", result)
	}

	if !strings.Contains(result, "}") {
		t.Errorf("Expected struct output to contain closing '}', got:\n%s", result)
	}
}

func TestFormatter_FormatConfig_SingleArg(t *testing.T) {
	formatter := NewFormatter()

	config := &Config{
		Functionality: Functionality{
			Name:   "single_arg_component",
			Script: "script.py",
			Args: []Arg{
				{Name: "single_arg"},
			},
		},
		Platforms: Platforms{
			Docker: Docker{
				Image: "ubuntu:20.04",
				Setup: []SetupBlock{
					{Type: "apt", Packages: []string{"ubuntu-dev-tools"}},
				},
			},
		},
	}

	result := formatter.FormatConfig(config)

	// Should show arguments section with single item
	if !strings.Contains(result, "Arguments:\n    - single_arg") {
		t.Errorf("Expected single argument to be formatted correctly, got:\n%s", result)
	}

	// Should show setup blocks
	if !strings.Contains(result, "Setup Blocks:") {
		t.Errorf("Expected setup blocks to be shown, got:\n%s", result)
	}
}
