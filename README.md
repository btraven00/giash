# Giash - Viash Config Parser and Image Builder

A command-line tool written in Go that parses viash configuration files (`config.vsh.yaml`) and provides structured output of their contents.

## Disclaimer

This is a personal project exploring porting a subset of the viash specification to Go.

For any reasonable goal, you should better refer to the [official implementation](https://github.com/viash-io/viash) instead. 

## Features

- Parse viash config files with proper error handling
- Multiple output formats (pretty-printed and Go struct representation)
- Configuration validation
- Built with Cobra CLI framework and Viper for configuration management
- Clean, modular Go code architecture

## Installation

### Prerequisites

- Go 1.21 or later

### Build from source

```bash
# Clone the repository
git clone <repository-url>
cd giash

# Download dependencies
go mod download

# Build the executable
go build -o giash

# Or install globally
go install
```

## Usage

### Basic Usage

Parse a viash config file and display its contents:

```bash
./giash parse config.vsh.yaml
```

### Command Options

- `--format, -f`: Output format (`pretty` or `struct`) - default: `pretty`
- `--validate-only, -v`: Only validate the config without showing contents
- `--help, -h`: Show help information

### Examples

```bash
# Parse with pretty output (default)
./giash parse example/config.vsh.yaml

# Parse with Go struct output
./giash parse --format=struct example/config.vsh.yaml

# Validate configuration only
./giash parse --validate-only example/config.vsh.yaml
```

## Supported Configuration Fields

The tool supports parsing the following viash configuration structure:

### Functionality Section
- `name`: Component name
- `namespace`: Organizational namespace
- `description`: Component description
- `script`: Path to the executable script
- `args`: List of command-line arguments (name field)

### Platforms Section
- `docker`: Docker platform configuration
  - `image`: Base Docker image
  - `setup`: List of setup commands

## Example Configuration

```yaml
functionality:
  name: my_component
  namespace: my_project
  description: A sample viash component
  script: script.py
  args:
    - name: input
    - name: output
    - name: verbose

platforms:
  docker:
    image: python:3.10
    setup:
      - pip install pandas
      - pip install numpy
```

## Project Structure

```
giash/
├── cmd/                    # CLI commands
│   ├── root.go            # Root command setup
│   └── parse.go           # Parse command implementation
├── pkg/                   # Core packages
│   └── config/            # Configuration parsing logic
│       ├── types.go       # Data structures
│       ├── parser.go      # YAML parsing logic
│       └── formatter.go   # Output formatting
├── example/               # Example configuration files
│   └── config.vsh.yaml   # Sample config for testing
├── main.go               # Application entry point
├── go.mod                # Go module definition
└── README.md             # This file
```

## Development

### Running Tests

```bash
go test ./...
```

### Code Style

This project follows standard Go conventions:
- Use `gofmt` for code formatting
- Follow effective Go guidelines
- Use meaningful package and function names
- Include proper error handling

### Dependencies

- [Cobra](https://github.com/spf13/cobra) - CLI framework
- [Viper](https://github.com/spf13/viper) - Configuration management
- [gopkg.in/yaml.v3](https://gopkg.in/yaml.v3) - YAML parsing

## Error Handling

The tool provides clear error messages for common issues:
- File not found
- Invalid YAML syntax
- Missing required fields
- Configuration validation errors

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

GPLv3. See LICENSE file for details.
