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
	Views     ViewConfig      `mapstructure:"views"`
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

type ViewConfig struct {
	SystemContext SystemContextViewConfig `mapstructure:"system-context"`
	Container     ContainerViewConfig     `mapstructure:"container"`
	Component     ComponentViewConfig     `mapstructure:"component"`
}

type SystemContextViewConfig struct {
	Key         string `mapstructure:"key"`
	Title       string `mapstructure:"title"`
	Description string `mapstructure:"description"`
	ScopeID     string `mapstructure:"scope-id"`
}

type ContainerViewConfig struct {
	Key         string `mapstructure:"key"`
	Title       string `mapstructure:"title"`
	Description string `mapstructure:"description"`
	ScopeID     string `mapstructure:"scope-id"`
}

type ComponentViewConfig struct {
	KeyPrefix           string `mapstructure:"key-prefix"`
	OverviewKey         string `mapstructure:"overview-key"`
	OverviewTitle       string `mapstructure:"overview-title"`
	OverviewDescription string `mapstructure:"overview-description"`
	FocusedDescription  string `mapstructure:"focused-description"`
	ScopeID             string `mapstructure:"scope-id"`

	MaxElements       int      `mapstructure:"max-elements"`
	MaxRelations      int      `mapstructure:"max-relations"`
	MinRelationWeight int      `mapstructure:"min-relation-weight"`
	FocusViewCount    int      `mapstructure:"focus-view-count"`
	Roots             []string `mapstructure:"roots"`
	HideRelationKinds []string `mapstructure:"hide-relation-kinds"`
}

type GeneratorConfig struct{}

type DiscoverConfig struct {
	IgnoredPkgPatterns  []string `mapstructure:"ignored-pkg-patterns"`
	IgnoredFilePatterns []string `mapstructure:"ignored-file-patterns"`
}

type AnalyzerConfig struct{}

type ResolverConfig struct {
	AggregationDepthMap  map[string]int `mapstructure:"aggregation-depth"`
	NameDepth            int            `mapstructure:"name-depth"`
	MaxDescriptionLength int            `mapstructure:"max-description-length"`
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
				NameDepth:            2,
				MaxDescriptionLength: 160,
			},
			Builder: BuilderConfig{
				SystemName: "Software System",
			},
		},
		Views: ViewConfig{
			SystemContext: SystemContextViewConfig{
				Key:         "SystemContext",
				Title:       "System Context",
				Description: "System context view",
				ScopeID:     "main_system",
			},
			Container: ContainerViewConfig{
				Key:         "Containers",
				Title:       "Containers",
				Description: "Container view",
				ScopeID:     "main_system",
			},
			Component: ComponentViewConfig{
				KeyPrefix:           "focused",
				OverviewKey:         "ComponentsOverview",
				OverviewTitle:       "Components Overview",
				OverviewDescription: "Overview component view",
				FocusedDescription:  "Focused component view",
				ScopeID:             "api_app",

				MaxElements:       15,
				MaxRelations:      30,
				MinRelationWeight: 1,
				FocusViewCount:    3,
				Roots:             []string{},
				HideRelationKinds: []string{"support"},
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

	if err := viper.ReadInConfig(); err != nil {
		var configFileNotFound viper.ConfigFileNotFoundError
		if errors.As(err, &configFileNotFound) {
			logger.Log.Info("no config file found, using default configuration", "path", path)
			return cfg, nil
		}
		return nil, err
	}

	logger.Log.Info("loaded configuration file", "config_file", viper.ConfigFileUsed())

	if err := viper.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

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
		"views", cfg.Views,
		"generator", cfg.Generator,
	)

	return cfg, nil
}
