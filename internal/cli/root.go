package cli

import (
	"log"
	"os"
	"strings"

	"github.com/DemidSergeev/gore/internal/config"
	"github.com/DemidSergeev/gore/internal/generator"
	"github.com/DemidSergeev/gore/internal/parser"
	"github.com/DemidSergeev/gore/internal/writer"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var rootCmd = &cobra.Command{
	Use:   "gore",
	Short: "Gore generates C4 Structurizr DSL from Go code",
	Run:   run,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	// Flags use the same names as the mapstructure tags
	rootCmd.Flags().String("project-dir", ".", "Path to source")
	rootCmd.Flags().String("dsl-path", "workspace.dsl", "Output path")
	rootCmd.Flags().String("system-name", "Software System", "Software system name")
	rootCmd.Flags().Int("aggregation-depth", 0, "Aggregation depth")

	// Helper flags for slices (Manual split needed as Viper handles these as strings)
	rootCmd.Flags().String("ignore-pkgs", "", "Comma-separated ignored packages")
	rootCmd.Flags().String("ignore-files", "", "Comma-separated ignored files")

	viper.BindPFlags(rootCmd.Flags())
}

func run(cmd *cobra.Command, args []string) {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Error loading config: %v", err)
	}

	// Manual override for slice-based flags that aren't natively handled by Unmarshal
	if ignPkgs := viper.GetString("ignore-pkgs"); ignPkgs != "" {
		cfg.Parser.Discover.IgnoredPkgPatterns = strings.Split(ignPkgs, ",")
	}
	if ignFiles := viper.GetString("ignore-files"); ignFiles != "" {
		cfg.Parser.Discover.IgnoredFilePatterns = strings.Split(ignFiles, ",")
	}

	// Logic flow
	model := parser.Parse(cfg.Path.ProjectDir, cfg.Parser)
	dslContent := generator.GenerateDSL(model, cfg.Generator)
	writer.OutputDSL(cfg.Path.DSLPath, dslContent)
}
