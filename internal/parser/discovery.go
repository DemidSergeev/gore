package parser

import (
	"fmt"
	"go/ast"
	"log"
	"slices"

	"github.com/DemidSergeev/gore/internal/config"
	"golang.org/x/tools/go/packages"
)

func discoverPkgs(dir string, cfg config.DiscoverConfig) ([]*packages.Package, string) {
	pkgs := loadPkgs(dir)
	filteredPkgs := filterPkgs(pkgs, cfg.IgnoredPkgNames, cfg.IgnoredFileNames)
	mainModuleName, _ := getMainModuleName(pkgs)
	log.Printf("Module name: %s\n", mainModuleName)
	return filteredPkgs, mainModuleName
}

func loadPkgs(dir string) []*packages.Package {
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

func filterPkgs(pkgs []*packages.Package, ignoredPkgNames []string, ignoredFileNames []string) []*packages.Package {
	var filteredPkgs []*packages.Package
	for _, pkg := range pkgs {
		if !slices.Contains(ignoredPkgNames, pkg.Name) {
			pkg.Syntax = filterFiles(pkg.Syntax, ignoredFileNames)
			if len(pkg.Syntax) != 0 {
				filteredPkgs = append(filteredPkgs, pkg)
			}
		}
	}

	return filteredPkgs
}

func filterFiles(files []*ast.File, ignoredFileNames []string) []*ast.File {
	var filteredFiles []*ast.File
	for _, file := range files {
		if !slices.Contains(ignoredFileNames, file.Name.Name) {
			filteredFiles = append(filteredFiles, file)
		}
	}

	return filteredFiles
}

// getMainModuleName extracts the main module path from the loaded package information.
func getMainModuleName(pkgs []*packages.Package) (string, error) {
	for _, pkg := range pkgs {
		if pkg.Module != nil && pkg.Module.Main {
			return pkg.Module.Path, nil
		}
	}
	return "", fmt.Errorf("can't get main module name")
}
