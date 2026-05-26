package parser

import (
	"fmt"
	"go/ast"
	"regexp"

	"github.com/DemidSergeev/gore/internal/config"
	"github.com/DemidSergeev/gore/internal/logger"
	"golang.org/x/tools/go/packages"
)

type DiscoveredPackage struct {
	Package      *packages.Package
	PkgPath      string
	Name         string
	GoFiles      []string
	IsMainModule bool
	IsCommand    bool
}

func discoverPkgs(dir string, cfg config.DiscoverConfig) ([]DiscoveredPackage, error) {
	pkgs, err := loadPkgs(dir)
	if err != nil {
		return nil, fmt.Errorf("failed to discover packages in %q: %w", dir, err)
	}
	logger.Log.Info("initial packages loaded", "initial_count", len(pkgs))

	filteredPkgs := filterPkgs(pkgs, cfg.IgnoredPkgPatterns, cfg.IgnoredFilePatterns)
	logger.Log.Info("package discovery completed", "remaining_count", len(filteredPkgs))

	discovered := make([]DiscoveredPackage, 0, len(filteredPkgs))
	for _, pkg := range filteredPkgs {
		discovered = append(discovered, makeDiscoveredPackage(pkg))
	}

	return discovered, nil
}

func makeDiscoveredPackage(pkg *packages.Package) DiscoveredPackage {
	isMainModule := false
	if pkg.Module != nil {
		isMainModule = pkg.Module.Main
	}

	return DiscoveredPackage{
		Package:      pkg,
		PkgPath:      pkg.PkgPath,
		Name:         pkg.Name,
		GoFiles:      pkg.GoFiles,
		IsMainModule: isMainModule,
		IsCommand:    isCommandPackage(pkg),
	}
}

func isCommandPackage(pkg *packages.Package) bool {
	if pkg.Name == "main" {
		return true
	}
	return false
}

func loadPkgs(dir string) ([]*packages.Package, error) {
	cfg := &packages.Config{
		Mode: packages.NeedName | packages.NeedImports |
			packages.NeedDeps | packages.NeedFiles |
			packages.NeedModule | packages.NeedSyntax,
		Dir: dir,
	}

	pkgs, err := packages.Load(cfg, "./...")
	if err != nil {
		return nil, fmt.Errorf("failed to load Go packages from %q: %w", dir, err)
	}
	return pkgs, nil
}

func filterPkgs(pkgs []*packages.Package, ignoredPkgPatterns []string, ignoredFilePatterns []string) []*packages.Package {
	var filteredPkgs []*packages.Package
	for _, pkg := range pkgs {
		if matchesAny(ignoredPkgPatterns, pkg.PkgPath) {
			logger.Log.Debug("package excluded by pattern", "pkg", pkg.PkgPath)
			continue
		}

		newSyntax := make([]*ast.File, 0)
		newGoFiles := make([]string, 0)

		for i, filePath := range pkg.GoFiles {
			if !matchesAny(ignoredFilePatterns, filePath) {
				newSyntax = append(newSyntax, pkg.Syntax[i])
				newGoFiles = append(newGoFiles, filePath)
			} else {
				logger.Log.Debug("file excluded by pattern", "file", filePath)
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
			logger.Log.Warn("invalid regex pattern", "pattern", pattern, "err", err)
			continue
		}
		if matched {
			return true
		}
	}
	return false
}
