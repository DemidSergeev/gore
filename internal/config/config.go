package config

import (
	"errors"
	"fmt"
	"strings"

	"github.com/DemidSergeev/gore/internal/logger"
	"github.com/spf13/viper"
)

type Config struct {
	Path      PathConfig      `mapstructure:"path"`
	Parser    ParserConfig    `mapstructure:"parser"`
	Generator GeneratorConfig `mapstructure:"generator"`
}

type PathConfig struct {
	ProjectDir   string `mapstructure:"project-dir"`
	RegistryPath string `mapstructure:"registry-path"`
	DSLPath      string `mapstructure:"dsl-path"`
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
	AggregationDepthMap map[string]int `mapstructure:"aggregation-depth"`
	NameDepth           int            `mapstructure:"name-depth"`
}

type BuilderConfig struct {
	SystemName string `mapstructure:"system-name"`
}

func DefaultConfig() *Config {
	return &Config{
		Path: PathConfig{
			ProjectDir:   ".",
			RegistryPath: "configs/registry.yaml",
			DSLPath:      "workspace.dsl",
		},
		Parser: ParserConfig{
			Discover: DiscoverConfig{
				IgnoredPkgPatterns:  []string{},
				IgnoredFilePatterns: []string{`.*_test\.go$`},
			},
			Analyzer: AnalyzerConfig{},
			Resolver: ResolverConfig{
				AggregationDepthMap: map[string]int{
					"default": 0,
				},
				NameDepth: 1,
			},
			Builder: BuilderConfig{
				SystemName: "Software System",
			},
		},
		Generator: GeneratorConfig{},
	}
}

func LoadConfig(path string) (*Config, error) {
	cfg := DefaultConfig()

	viper.SetConfigFile(path)

	viper.SetEnvPrefix("GORE")
	viper.AutomaticEnv()

	// Attempt to read the config file
	if err := viper.ReadInConfig(); err != nil {
		var configFileNotFound viper.ConfigFileNotFoundError
		if errors.As(err, &configFileNotFound) {
			logger.Log.Info("no config file found, using default configuration", "path", path)
			return cfg, nil
		}
		return nil, err
	}

	logger.Log.Info("loaded configuration file", "config_file", viper.ConfigFileUsed())

	// Unmarshal merges everything (Defaults + File + Env + Flags) into the struct
	if err := viper.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// Manual override for slice-based flags that aren't natively handled by Unmarshal
	if ignPkgs := viper.GetString("ignore-pkgs"); ignPkgs != "" {
		cfg.Parser.Discover.IgnoredPkgPatterns = strings.Split(ignPkgs, ",")
	}
	if ignFiles := viper.GetString("ignore-files"); ignFiles != "" {
		cfg.Parser.Discover.IgnoredFilePatterns = strings.Split(ignFiles, ",")
	}

	logger.Log.Debug(
		"final configuration",
		"path", cfg.Path,
		"parser", cfg.Parser,
		"generator", cfg.Generator,
	)

	return cfg, nil
}
