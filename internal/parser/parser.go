package parser

import (
	"log"

	"github.com/DemidSergeev/gore/internal/config"
	"github.com/DemidSergeev/gore/internal/model"
	"golang.org/x/tools/go/packages"
)

// Parse analyzes the Go project at the specified directory and constructs a C4 model representation.
func Parse(dir string, cfg config.ParserConfig) model.Model {
	pkgs := loadPackages(dir)

	mainModule, err := getMainModuleName(pkgs)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}
	log.Printf("Module name: %s\n", mainModule)

	fullComponentMap, aggregatedComponents := buildComponents(pkgs, mainModule, cfg)
	relations := buildRelations(pkgs, fullComponentMap)

	return model.Model{
		Components: aggregatedComponents,
		Relations:  relations,
	}
}

// loadPackages scans the directory and loads Go packages with their dependencies and syntax trees.
func loadPackages(dir string) []*packages.Package {
	cfg := &packages.Config{
		Mode: packages.NeedName | packages.NeedImports |
			packages.NeedDeps | packages.NeedFiles |
			packages.NeedModule | packages.NeedSyntax,
		Dir: dir,
	}

	pkgs, err := packages.Load(cfg, "./...")
	if err != nil {
		log.Fatalf("Error: load packages: %v", err)
	}
	return pkgs
}
