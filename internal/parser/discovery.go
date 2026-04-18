package parser

import (
	"go/ast"
	"log"
	"regexp"

	"github.com/DemidSergeev/gore/internal/config"
	"golang.org/x/tools/go/packages"
)

func discoverPkgs(dir string, cfg config.DiscoverConfig) []*packages.Package {
	pkgs := loadPkgs(dir)
	filteredPkgs := filterPkgs(pkgs, cfg.IgnoredPkgPatterns, cfg.IgnoredPkgPatterns)
	return filteredPkgs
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

func filterPkgs(pkgs []*packages.Package, ignoredPkgPatterns []string, ignoredFilePatterns []string) []*packages.Package {
	var filteredPkgs []*packages.Package
	for _, pkg := range pkgs {
		if matchesAny(ignoredPkgPatterns, pkg.PkgPath) {
			continue
		}

		newSyntax := make([]*ast.File, 0)
		newGoFiles := make([]string, 0)

		for i, filePath := range pkg.GoFiles {
			if !matchesAny(ignoredFilePatterns, filePath) {
				newSyntax = append(newSyntax, pkg.Syntax[i])
				newGoFiles = append(newGoFiles, filePath)
			}
		}

		pkg.Syntax = newSyntax
		pkg.GoFiles = newGoFiles

		// Only keep the package if it still has source files
		if len(pkg.Syntax) != 0 {
			filteredPkgs = append(filteredPkgs, pkg)
		}
	}

	return filteredPkgs
}

// matchesAny returns true if the text matches any of the provided regex patterns
func matchesAny(patterns []string, text string) bool {
	for _, pattern := range patterns {
		matched, err := regexp.MatchString(pattern, text)
		if err != nil {
			log.Printf("Warning: invalid regex pattern %q: %v", pattern, err)
			continue
		}
		if matched {
			return true
		}
	}
	return false
}
