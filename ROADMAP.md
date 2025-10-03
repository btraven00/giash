MVP Spec: Viash Config Parser

The goal of this MVP is to create a command-line tool in Go that can parse a basic config.vsh.yaml file and print a structured representation of its contents to the console. This validates that the core parsing logic is working correctly.

Core Functionality

    Read a YAML file: The tool must accept a single command-line argument: the path to a config.vsh.yaml file.

    Parse Essential Fields: It must parse the YAML content into corresponding Go structs. The MVP should focus on the most critical fields needed to understand a component's functionality and its Docker environment.

    Print Parsed Data: The tool should print the populated Go structs to the standard output to confirm successful parsing.

Supported YAML Structure

The MVP must support the following fields within the config.vsh.yaml file:

    functionality: The main section describing what the component does.

        name: The name of the component (e.g., my_component).

        namespace: The organizational group for the component (e.g., my_project).

        description: A brief summary of the component's purpose.

        script: The path to the executable script (e.g., script.py).

        args: A list of command-line arguments. For the MVP, just parse the argument name (name).

    platforms: The section defining execution environments.

        docker: The Docker platform configuration.

            image: The base Docker image to use (e.g., python:3.10).

            setup: A list of shell commands to run for setting up the environment (e.g., pip install pandas).

Technical Requirements

    Language: Go (version 1.20 or later).

    External Libraries: Use the gopkg.in/yaml.v3 package for YAML parsing.

    Output: The output should be a simple, human-readable dump of the parsed data.

Example Go Structs

The agent should define Go structs that map to the YAML structure. Here's a suggested layout:
Go

package main

// Config is the top-level structure for the viash config file.
type Config struct {
	Functionality Functionality `yaml:"functionality"`
	Platforms     Platforms     `yaml:"platforms"`
}

// Functionality defines the component's script and metadata.
type Functionality struct {
	Name        string `yaml:"name"`
	Namespace   string `yaml:"namespace"`
	Description string `yaml:"description"`
	Script      string `yaml:"script"`
	Args        []Arg  `yaml:"args"`
}

// Arg represents a single command-line argument.
type Arg struct {
	Name string `yaml:"name"`
	// Other fields like 'type', 'description' can be ignored for the MVP.
}

// Platforms defines the execution environments.
type Platforms struct {
	Docker Docker `yaml:"docker"`
}

// Docker defines the Docker container configuration.
type Docker struct {
	Image string   `yaml:"image"`
	Setup []string `yaml:"setup"`
}

Example Command-Line Usage

The final executable should work as follows:
Bash

# Usage
./viash-parser /path/to/config.vsh.yaml

# Example Output (can be a simple struct print)
Functionality: {Name:my_component Namespace:my_project ...}
Platforms: {Docker:{Image:python:3.10 Setup:[pip install pandas]}}

Definition of Done ✅

The MVP is complete when the Go program can:

    Be compiled into a single executable named viash-parser.

    Successfully parse a config.vsh.yaml file containing all the fields listed in the "Supported YAML Structure" section without errors.

    Print the parsed data to the console.

    Handle basic errors gracefully (e.g., file not found).
