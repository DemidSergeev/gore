package parser

import (
	"fmt"
	"log"
	"slices"
	"strings"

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

	compMap, components := buildComponents(pkgs, mainModule, cfg)
	relations := buildRelations(pkgs, compMap)

	return model.Model{
		Components: components,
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

// buildComponents identifies internal module packages and converts them into model components.
func buildComponents(pkgs []*packages.Package, mainModule string, cfg config.ParserConfig) (map[string]*model.Component, []model.Component) {
	compMap := make(map[string]*model.Component)
	var components []model.Component

	filteredPkgs := filter(pkgs, cfg)
	for _, pkg := range filteredPkgs {
		if !isFromModule(pkg.PkgPath, mainModule) {
			continue
		}

		pathInModule := getPathInModule(pkg.PkgPath, mainModule)
		doc := extractPackageDoc(pkg)

		comp := &model.Component{
			ID:          pathInModule,
			Name:        pkg.Name,
			Description: doc,
		}

		if comp.Description == "" {
			comp.Description = "Go Package: " + comp.ID
		}

		compMap[pkg.PkgPath] = comp
		components = append(components, *comp)
	}

	return compMap, components
}

func filter(pkgs []*packages.Package, cfg config.ParserConfig) []*packages.Package {
	var filteredPkgs []*packages.Package
	for _, pkg := range pkgs {
		if !slices.Contains(cfg.IgnoredComponentNames, pkg.Name) {
			filteredPkgs = append(filteredPkgs, pkg)
		}
	}

	return filteredPkgs
}

// extractPackageDoc retrieves the package-level documentation comment from the source files.
func extractPackageDoc(pkg *packages.Package) string {
	for _, file := range pkg.Syntax {
		if file.Doc != nil {
			text := strings.TrimSpace(file.Doc.Text())
			if text != "" {
				return text
			}
		}
	}
	return ""
}

// buildRelations establishes dependencies between components based on internal package imports.
func buildRelations(pkgs []*packages.Package, compMap map[string]*model.Component) []model.Relation {
	var relations []model.Relation
	relationCheck := make(map[string]bool)

	for _, pkg := range pkgs {
		fromComp, ok := compMap[pkg.PkgPath]
		if !ok {
			continue
		}

		for impPath := range pkg.Imports {
			toComp, ok := compMap[impPath]
			if !ok {
				continue
			}

			relKey := fromComp.ID + "->" + toComp.ID
			if !relationCheck[relKey] {
				relations = append(relations, model.Relation{
					From:        fromComp,
					To:          toComp,
					Description: "Uses",
				})
				relationCheck[relKey] = true
			}
		}
	}

	return relations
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

// isFromModule determines if a given package path belongs to the project's main module.
func isFromModule(pkgPath string, moduleName string) bool {
	return strings.HasPrefix(pkgPath, moduleName)
}

// getPathInModule returns a relative path of the package within the module, using 'root' for the base directory.
func getPathInModule(pkgPath string, moduleName string) string {
	if pkgPath == moduleName {
		return "root"
	}
	return strings.TrimPrefix(pkgPath, moduleName+"/")
}
