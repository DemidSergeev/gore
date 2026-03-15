package config

// Config holds the global configuration for the program.
type Config struct {
	Parser    ParserConfig
	Generator GeneratorConfig
}

// ParserConfig holds settings specific to the source code analysis.
type ParserConfig struct {
	// IgnoredPkgNames specifies package names that should be excluded from the model.
	IgnoredPkgNames []string
	// IgnoredFileNames specifies file names that should be excluded from the model.
	IgnoredFileNames []string

	// AggregationDepth determines the maximum level of package nesting to be treated as unique components.
	// Packages located deeper than this depth are collapsed into their ancestor at the specified level.
	// For example, with Depth=2: "internal/billing/invoice/repository" becomes "internal/billing".
	// A value of 0 disables aggregation, treating every package as a separate component.
	AggregationDepth int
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
			IgnoredPkgNames:  []string{"test", "errors", "log"},
			IgnoredFileNames: []string{},
			AggregationDepth: 2,
		},
	}
}
