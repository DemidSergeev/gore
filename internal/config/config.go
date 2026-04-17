package config

// Config holds the global configuration for the program.
type Config struct {
	Parser    ParserConfig
	Generator GeneratorConfig
}

// ParserConfig holds settings specific to the source code analysis.
type ParserConfig struct {
	Discover DiscoverConfig
	Analyzer AnalyzerConfig
	Resolver ResolverConfig
	Builder  BuilderConfig
}

// GeneratorConfig holds settings specific to the C4-model generation.
type GeneratorConfig struct {
}

type DiscoverConfig struct {
	// IgnoredPkgPatterns matches against package names that should be excluded from the model.
	IgnoredPkgPatterns []string
	// IgnoredFilePatterns matches against file names that should be excluded from the model.
	IgnoredFilePatterns []string
}

type AnalyzerConfig struct {
}

type ResolverConfig struct {
	// AggregationDepth determines the maximum level of package nesting to be treated as unique components.
	// Packages located deeper than this depth are collapsed into their ancestor at the specified level.
	// For example, with Depth=2: "internal/billing/invoice/repository" becomes "internal/billing".
	// A value of 0 disables aggregation, treating every package as a separate component.
	AggregationDepth int
}

type BuilderConfig struct {
	SystemName string
}

// DefaultConfig returns a configuration with sensible default values.
func DefaultConfig() *Config {
	return &Config{
		Generator: GeneratorConfig{},
		Parser: ParserConfig{
			Discover: DiscoverConfig{
				IgnoredPkgPatterns:  []string{`test`, `errors`, `log`, `mock`},
				IgnoredFilePatterns: []string{`.*_test\.go$`},
			},
			Analyzer: AnalyzerConfig{},
			Resolver: ResolverConfig{
				AggregationDepth: 5,
			},
			Builder: BuilderConfig{
				SystemName: "Software System",
			},
		},
	}
}
