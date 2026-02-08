package main

import (
	"flag"
	"log"
	"os"

	"github.com/DemidSergeev/gore/internal/generator"
	"github.com/DemidSergeev/gore/internal/parser"
)

func main() {
	inputPath := flag.String("path", "./examples/go-rest-api", "Path to directory containing Go source files")
	outputPath := flag.String("out", "/home/demid/structurizr/2-generated/workspace.dsl", "Path for resulting Structurizr DSL file")
	systemName := flag.String("system-name", "Albums API", "Software system name")
	flag.Parse()

	if _, err := os.Stat(*inputPath); os.IsNotExist(err) {
		log.Fatalf("Error: path %q des not exist", *inputPath)
	}

	log.Printf("Analyzing files in: %q\n", *inputPath)
	model := parser.Parse(*inputPath)

	dslContent := generator.GenerateDSL(model, *systemName)

	err := os.WriteFile(*outputPath, []byte(dslContent), 0644)
	if err != nil {
		log.Fatalf("Error: write failed: %v", err)
	}

	log.Printf("DSL saved to: %q\n", *outputPath)
}
