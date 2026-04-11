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
	Linker   LinkerConfig
}

// GeneratorConfig holds settings specific to the C4-model generation.
type GeneratorConfig struct {
}

type DiscoverConfig struct {
	// IgnoredPkgNames specifies package names that should be excluded from the model.
	IgnoredPkgNames []string
	// IgnoredFileNames specifies file names that should be excluded from the model.
	IgnoredFileNames []string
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

type LinkerConfig struct {
}

// DefaultConfig returns a configuration with sensible default values.
func DefaultConfig() *Config {
	return &Config{
		Generator: GeneratorConfig{},
		Parser: ParserConfig{
			Discover: DiscoverConfig{
				IgnoredPkgNames:  []string{"test", "errors", "log"},
				IgnoredFileNames: []string{},
			},
			Analyzer: AnalyzerConfig{},
			Resolver: ResolverConfig{
				AggregationDepth: 2,
			},
			Builder: BuilderConfig{
				SystemName: "Software System",
			},
			Linker: LinkerConfig{},
		},
	}
}
