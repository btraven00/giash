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
	Image string       `yaml:"image"`
	Setup []SetupBlock `yaml:"setup"`
}

// SetupBlock defines a setup configuration block.
// Fields marked with ✅ are officially supported by viash
// Fields marked with ⚠️ are experimental/inferred
type SetupBlock struct {
	Type string `yaml:"type"` // ✅ Official

	// Common fields
	Packages []string `yaml:"packages,omitempty"` // ✅ Official (python, apt, apk, r)
	Script   string   `yaml:"script,omitempty"`   // ✅ Official (r, native)

	// Docker-specific fields ⚠️ EXPERIMENTAL - structure inferred
	Run  string   `yaml:"run,omitempty"`  // ⚠️ Inferred
	Copy []string `yaml:"copy,omitempty"` // ⚠️ Inferred
	Add  []string `yaml:"add,omitempty"`  // ⚠️ Inferred
	Env  []string `yaml:"env,omitempty"`  // ⚠️ Inferred

	// R-specific fields ✅ OFFICIALLY SUPPORTED per viash.io docs
	Cran      []string `yaml:"cran,omitempty"`      // ✅ Official
	Bioc      []string `yaml:"bioc,omitempty"`      // ✅ Official
	GitHub    []string `yaml:"github,omitempty"`    // ✅ Official
	GitLab    []string `yaml:"gitlab,omitempty"`    // ✅ Official
	Git       []string `yaml:"git,omitempty"`       // ✅ Official
	Url       []string `yaml:"url,omitempty"`       // ✅ Official
	Svn       []string `yaml:"svn,omitempty"`       // ✅ Official
	Bitbucket []string `yaml:"bitbucket,omitempty"` // ✅ Official

	// R-specific options ✅ OFFICIALLY SUPPORTED
	BiocForceInstall *bool `yaml:"bioc_force_install,omitempty"` // ✅ Official
	WarningsAsErrors *bool `yaml:"warnings_as_errors,omitempty"` // ✅ Official
}
