package main

import (
	"flag"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/DemidSergeev/gore/internal/config"
	"github.com/DemidSergeev/gore/internal/generator"
	"github.com/DemidSergeev/gore/internal/parser"
)

func main() {
	cfg := config.DefaultConfig()

	// Define flags
	inputPath := flag.String("path", "./examples/go-rest-api", "Path to directory containing Go source files")
	outputPath := flag.String("out", "/home/demid/structurizr/2-generated/workspace.dsl", "Path for resulting Structurizr DSL file")
	systemName := flag.String("system-name", cfg.Parser.Builder.SystemName, "Software system name")
	ignoredPkgNames := flag.String("ignore-pkgs", strings.Join(cfg.Parser.Discover.IgnoredPkgPatterns, ","), "Comma-separated list of package names to ignore")
	ignoredFileNames := flag.String("ignore-files", strings.Join(cfg.Parser.Discover.IgnoredPkgPatterns, ","), "Comma-separated list of file names to ignore")
	aggregationDepth := flag.Int("aggregation-depth", cfg.Parser.Resolver.AggregationDepth, "Maximum level of package nesting to be treated as unique components. 0 - disable aggregation.")

	flag.Parse()

	// Map flags back to config object
	cfg.Parser.Builder.SystemName = *systemName
	if *ignoredPkgNames != "" {
		cfg.Parser.Discover.IgnoredPkgPatterns = strings.Split(*ignoredPkgNames, ",")
	}
	if *ignoredFileNames != "" {
		cfg.Parser.Discover.IgnoredFilePatterns = strings.Split(*ignoredFileNames, ",")
	}
	cfg.Parser.Resolver.AggregationDepth = *aggregationDepth

	// Validate input
	if _, err := os.Stat(*inputPath); os.IsNotExist(err) {
		log.Fatalf("Error: path %q des not exist", *inputPath)
	}

	log.Printf("Analyzing files in: %q\n", *inputPath)

	model := parser.Parse(*inputPath, cfg.Parser)

	dslContent := generator.GenerateDSL(model, cfg.Generator)

	outputDir := filepath.Dir(*outputPath)
	err := os.MkdirAll(outputDir, 0755)
	if err != nil {
		log.Fatalf("Error: failed to create directory %q: %v", outputDir, err)
	}

	err = os.WriteFile(*outputPath, []byte(dslContent), 0644)
	if err != nil {
		log.Fatalf("Error: write failed: %v", err)
	}

	log.Printf("DSL saved to: %q\n", *outputPath)
}
