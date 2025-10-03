package config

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
