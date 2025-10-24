MVP Spec: Viash Config Parser & Docker Builder

The goal of this MVP is to create a command-line tool in Go that can parse a basic config.vsh.yaml file, print a structured representation of its contents to the console, and build minimal Docker images based on the configuration. This validates that the core parsing logic is working correctly and provides basic Docker image generation capabilities.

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

            setup: A list of setup blocks for configuring the environment. Each setup block has:
                - type: The type of setup (docker, python, r, apt, apk, native)
                - Specific fields depending on the type (packages, script, run, etc.)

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
	Image string      `yaml:"image"`
	Setup []SetupBlock `yaml:"setup"`
}

// SetupBlock defines a setup configuration block.
type SetupBlock struct {
	Type     string   `yaml:"type"`
	Packages []string `yaml:"packages,omitempty"`
	Script   string   `yaml:"script,omitempty"`
	Run      string   `yaml:"run,omitempty"`
	Copy     []string `yaml:"copy,omitempty"`
	Add      []string `yaml:"add,omitempty"`
	Env      []string `yaml:"env,omitempty"`
	// R-specific fields
	Cran   []string `yaml:"cran,omitempty"`
	Bioc   []string `yaml:"bioc,omitempty"`
	GitHub []string `yaml:"github,omitempty"`
}

Example Command-Line Usage

The final executable should work as follows:
Bash

# Usage
./viash-parser /path/to/config.vsh.yaml

# Example Output (can be a simple struct print)
Functionality: {Name:my_component Namespace:my_project ...}
Platforms: {Docker:{Image:python:3.10 Setup:[pip install pandas]}}

Extended MVP Requirements: Docker Image Building

## ⚠️ Viash Specification Compliance

**OFFICIALLY SUPPORTED** by Viash (verified against viash.io documentation and real examples):
- ✅ `type: python` with `packages` field
- ✅ `type: r` with `cran`, `bioc`, `github`, `packages` fields  
- ✅ `type: apt` with `packages` field
- ✅ `type: apk` with `packages` field
- ✅ `type: native` (custom shell commands)

**PARTIALLY SUPPORTED** (inferred from documentation):
- ⚠️ `type: docker` (documented but field structure unclear)

**EXTENSIONS** (not confirmed in official spec):
- 🔍 Docker-specific fields: `run`, `copy`, `add`, `env` (reasonable inference)

Based on official examples from openproblems-bio and viash.io documentation.

Core Docker Functionality

    Generate Dockerfile: The tool must be able to generate a minimal Dockerfile from the parsed config.vsh.yaml configuration.

    Build Docker Image: The tool must be able to build a Docker image using the generated Dockerfile and the Docker daemon.

    Support Setup Types: The tool must support the following viash setup block types:
        - docker: Custom Docker commands (RUN, COPY, ADD, etc.)
        - python: Python package installation via pip
        - r: R package installation from CRAN, Bioconductor, GitHub
        - apt: APT package manager for Debian/Ubuntu-based images
        - apk: APK package manager for Alpine-based images
        - native: Custom shell commands

Supported Setup Structure

The MVP must support the following setup configurations within the platforms.docker section:

    setup: A list of setup blocks for configuring the Docker environment.

        type: docker - Custom Docker commands ⚠️ (EXPERIMENTAL - structure inferred)
            run: Shell commands to execute (RUN instruction)
            copy: Files to copy (COPY instruction)
            add: Files/URLs to add (ADD instruction)
            env: Environment variables (ENV instruction)

        type: python - Python package management ✅ (OFFICIALLY SUPPORTED)
            packages: List of pip packages to install
            script: Custom Python installation script (EXTENSION)

        type: r - R package management ✅ (OFFICIALLY SUPPORTED)
            cran: CRAN packages to install
            bioc: Bioconductor packages to install
            github: GitHub packages (format: "user/repo")
            packages: Alternative field for CRAN packages
            script: Custom R installation script

        type: apt - APT package management (Debian/Ubuntu) ✅ (OFFICIALLY SUPPORTED)
            packages: List of apt packages to install

        type: apk - APK package management (Alpine) ✅ (OFFICIALLY SUPPORTED)  
            packages: List of apk packages to install

        type: native - Custom shell commands ✅ (OFFICIALLY SUPPORTED)
            script: Shell commands to run

Example Extended Configuration

functionality:
  name: data_processor
  namespace: analysis
  description: Data processing component with Python and R dependencies
  script: process_data.py
  args:
    - name: input
    - name: output

platforms:
  docker:
    image: python:3.10-slim
    setup:
      - type: apt                    # ✅ OFFICIALLY SUPPORTED
        packages: 
          - curl
          - wget
          - build-essential
      - type: python                 # ✅ OFFICIALLY SUPPORTED
        packages:
          - pandas>=1.5.0
          - numpy
          - scikit-learn
      - type: r                      # ✅ OFFICIALLY SUPPORTED
        cran:                        # ✅ Official field
          - ggplot2
          - dplyr
        bioc:                        # ✅ Official field
          - Biostrings
        github:                      # ✅ Official field
          - tidyverse/readr
      - type: docker                 # ⚠️ EXPERIMENTAL (structure inferred)
        run: |
          mkdir -p /app/data
          chmod 755 /app/data
        env:
          - PYTHONPATH=/app
      - type: native                 # ✅ OFFICIALLY SUPPORTED
        script: |
          echo "Setting up custom environment"
          ln -s /usr/bin/python3 /usr/bin/python

Extended Command Usage

# Generate Dockerfile only
./viash-parser build --dockerfile-only config.vsh.yaml

# Generate Dockerfile and build image
./viash-parser build config.vsh.yaml

# Build with custom image name
./viash-parser build --name my-component:latest config.vsh.yaml

# Build and push to registry
./viash-parser build --push --name my-registry/component:v1.0 config.vsh.yaml

Docker Template System

The tool should use a minimal Dockerfile template that supports:
    - Base image selection from config.vsh.yaml
    - Package manager detection (apt for Ubuntu/Debian, apk for Alpine)
    - Multi-stage builds for optimized images
    - Proper layer caching for faster rebuilds
    - Security best practices (non-root user, minimal attack surface)

Definition of Done ✅

The MVP is complete when the Go program can:

    Be compiled into a single executable named viash-parser.

    Successfully parse a config.vsh.yaml file containing all the fields listed in the "Supported YAML Structure" section without errors.

    Print the parsed data to the console.

    Handle basic errors gracefully (e.g., file not found).

    Generate valid Dockerfiles from viash configurations.

    Build Docker images using the Docker daemon.

    Support all specified setup block types (docker, python, r, apt, apk, native).

    Handle Docker build errors gracefully with clear error messages.

    Provide options for Dockerfile generation only or full image building.
