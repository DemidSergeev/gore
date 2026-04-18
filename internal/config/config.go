package config

import (
	"errors"
	"log"

	"github.com/spf13/viper"
)

type Config struct {
	Path      PathConfig      `mapstructure:"path"`
	Parser    ParserConfig    `mapstructure:"parser"`
	Generator GeneratorConfig `mapstructure:"generator"`
}

type PathConfig struct {
	ProjectDir string `mapstructure:"project-dir"`
	DSLPath    string `mapstructure:"dsl-path"`
}

type ParserConfig struct {
	Discover DiscoverConfig `mapstructure:"discover"`
	Analyzer AnalyzerConfig `mapstructure:"analyzer"`
	Resolver ResolverConfig `mapstructure:"resolver"`
	Builder  BuilderConfig  `mapstructure:"builder"`
}

type GeneratorConfig struct{}

type DiscoverConfig struct {
	IgnoredPkgPatterns  []string `mapstructure:"ignored-pkg-patterns"`
	IgnoredFilePatterns []string `mapstructure:"ignored-file-patterns"`
}

type AnalyzerConfig struct{}

type ResolverConfig struct {
	AggregationDepth int `mapstructure:"aggregation-depth"`
}

type BuilderConfig struct {
	SystemName string `mapstructure:"system-name"`
}

func DefaultConfig() *Config {
	return &Config{
		Path: PathConfig{
			ProjectDir: ".",
			DSLPath:    "workspace.dsl",
		},
		Parser: ParserConfig{
			Discover: DiscoverConfig{
				IgnoredPkgPatterns:  []string{},
				IgnoredFilePatterns: []string{`.*_test\.go$`},
			},
			Analyzer: AnalyzerConfig{},
			Resolver: ResolverConfig{
				AggregationDepth: 0,
			},
			Builder: BuilderConfig{
				SystemName: "Software System",
			},
		},
		Generator: GeneratorConfig{},
	}
}

func LoadConfig() (*Config, error) {
	cfg := DefaultConfig()

	viper.SetConfigName(".gore")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")

	viper.SetEnvPrefix("GORE")
	viper.AutomaticEnv()

	// Attempt to read the config file
	if err := viper.ReadInConfig(); err != nil {
		var configFileNotFound viper.ConfigFileNotFoundError
		if !errors.As(err, &configFileNotFound) {
			return nil, err
		}
		log.Println("No .gore.yaml file found, using default configuration.")
	}

	log.Println("Using configuration file:", viper.ConfigFileUsed())

	// Unmarshal merges everything (Defaults + File + Env + Flags) into the struct
	if err := viper.Unmarshal(cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}
