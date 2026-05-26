package cli

import (
	"os"

	"github.com/DemidSergeev/gore/internal/config"
	"github.com/DemidSergeev/gore/internal/generator"
	"github.com/DemidSergeev/gore/internal/logger"
	"github.com/DemidSergeev/gore/internal/parser"
	"github.com/DemidSergeev/gore/internal/viewbuilder"
	"github.com/DemidSergeev/gore/internal/writer"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var rootCmd = &cobra.Command{
	Use:   "gore",
	Short: "GoRe reconstructs software architecture by generating C4 Structurizr DSL from Go code",
	RunE:  run,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().Bool("debug", false, "Enable debug logging")
	viper.BindPFlag("debug", rootCmd.PersistentFlags().Lookup("debug"))

	rootCmd.Flags().StringP("config", "f", "configs/gore.yaml", "Path to config file")
	viper.BindPFlag("config", rootCmd.Flags().Lookup("config"))

	rootCmd.Flags().String("project-dir", ".", "Path to source")
	viper.BindPFlag("path.project-dir", rootCmd.Flags().Lookup("project-dir"))

	rootCmd.Flags().String("dsl-path", "workspace.dsl", "Output path")
	viper.BindPFlag("path.dsl-path", rootCmd.Flags().Lookup("dsl-path"))

	rootCmd.Flags().String("system-name", "Software System", "Software system name")
	viper.BindPFlag("parser.builder.system-name", rootCmd.Flags().Lookup("system-name"))

	rootCmd.Flags().Int("aggregation-depth", 0, "Aggregation depth")
	viper.BindPFlag("parser.resolver.aggregation-depth.default", rootCmd.Flags().Lookup("aggregation-depth"))

	rootCmd.Flags().String("ignore-pkgs", "", "Comma-separated ignored packages")
	rootCmd.Flags().String("ignore-files", "", "Comma-separated ignored files")
}

func run(cmd *cobra.Command, args []string) error {
	logger.Init(viper.GetBool("debug"))

	cfg, err := config.LoadConfig(viper.GetString("config"))
	if err != nil {
		logger.Log.Error("failed to load config", "error", err)
		return err
	}

	if err = parser.LoadRegistry(cfg.Path.RegistryPath); err != nil {
		logger.Log.Error("failed to load registry", "error", err)
		return err
	}

	architectureModel, err := parser.Parse(cfg.Path.ProjectDir, cfg.Parser)
	if err != nil {
		logger.Log.Error("failed to parse packages into model", "project_dir", cfg.Path.ProjectDir, "error", err)
		return err
	}

	views := viewbuilder.BuildViews(architectureModel, cfg.Views)

	dslContent, err := generator.GenerateDSL(architectureModel, views, cfg.Generator)
	if err != nil {
		logger.Log.Error("failed to generate DSL", "error", err)
		return err
	}

	err = writer.OutputDSL(cfg.Path.DSLPath, dslContent)
	if err != nil {
		logger.Log.Error("failed to output DSL", "dsl_path", cfg.Path.DSLPath, "error", err)
		return err
	}

	return nil
}
