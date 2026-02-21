package config

// Config holds the global configuration for the program.
type Config struct {
	Parser    ParserConfig
	Generator GeneratorConfig
}

// ParserConfig holds settings specific to the source code analysis.
type ParserConfig struct {
	// IgnoredComponentNames specifies package names that should be excluded from the model.
	IgnoredComponentNames []string
}

// GeneratorConfig holds settings specific to the C4-model generation.
type GeneratorConfig struct {
	SystemName string
}

// DefaultConfig returns a configuration with sensible default values.
func DefaultConfig() *Config {
	return &Config{
		Generator: GeneratorConfig{
			SystemName: "Software System",
		},
		Parser: ParserConfig{
			IgnoredComponentNames: []string{"test", "errors"},
		},
	}
}
