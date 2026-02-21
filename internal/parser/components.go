package parser

import (
	"fmt"
	"slices"
	"strings"

	"github.com/DemidSergeev/gore/internal/config"
	"github.com/DemidSergeev/gore/internal/model"
	"golang.org/x/tools/go/packages"
)

type pkgDetails struct {
	relPath string
	doc     string
}

// buildComponents identifies internal module packages and converts them into model components.
func buildComponents(pkgs []*packages.Package, mainModule string, cfg config.ParserConfig) (map[string]*model.Component, []model.Component) {
	fullComponentMap := make(map[string]*model.Component)
	aggregatedComponentMap := make(map[string]*model.Component)

	aggregatedComponentContent := make(map[string][]pkgDetails)

	filteredPkgs := filter(pkgs, cfg.IgnoredComponentNames)
	for _, pkg := range filteredPkgs {
		if !isFromModule(pkg.PkgPath, mainModule) {
			continue
		}

		aggregatedPath := getAggregatedPath(pkg.PkgPath, mainModule, cfg.AggregationDepth)
		relPath := getPathInModule(pkg.PkgPath, mainModule)

		comp, exists := aggregatedComponentMap[aggregatedPath]
		if !exists {
			comp = &model.Component{
				ID:   aggregatedPath,
				Name: deriveName(aggregatedPath),
			}
			aggregatedComponentMap[aggregatedPath] = comp
		}

		aggregatedComponentContent[aggregatedPath] = append(aggregatedComponentContent[aggregatedPath], pkgDetails{
			relPath: relPath,
			doc:     extractPackageDoc(pkg),
		})

		fullComponentMap[pkg.PkgPath] = comp
	}

	fillDescriptions(aggregatedComponentContent, aggregatedComponentMap)

	var components []model.Component
	for _, c := range aggregatedComponentMap {
		components = append(components, *c)
	}
	slices.SortFunc(components, func(a model.Component, b model.Component) int { return strings.Compare(a.ID, b.ID) })

	return fullComponentMap, components
}

func fillDescriptions(aggrCompContent map[string][]pkgDetails, aggrCompMap map[string]*model.Component) {
	for aggregatedPath, details := range aggrCompContent {
		comp := aggrCompMap[aggregatedPath]
		isAggregated := len(details) > 1

		if !isAggregated {
			if details[0].doc != "" {
				comp.Description = details[0].doc
			} else {
				comp.Description = "Go Package: " + aggregatedPath
			}
			continue
		}

		comp.Description = fmt.Sprintf("Aggregated Component %q (%d packages)", comp.ID, len(details))

		if hasAnyDoc(details) {
			comp.Properties = aggregatedComponentProperties(details)
		}
	}
}

func hasAnyDoc(details []pkgDetails) bool {
	for _, d := range details {
		if d.doc != "" {
			return true
		}
	}
	return false
}

func aggregatedComponentProperties(details []pkgDetails) map[string]string {
	properties := make(map[string]string)

	for _, d := range details {
		key := fmt.Sprintf("Package: %s", deriveName(d.relPath))
		val := d.doc
		if val == "" {
			val = "No description"
		}
		properties[key] = val
	}
	return properties
}

func filter(pkgs []*packages.Package, ignoredComponentNames []string) []*packages.Package {
	var filteredPkgs []*packages.Package
	for _, pkg := range pkgs {
		if !slices.Contains(ignoredComponentNames, pkg.Name) {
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
			text = strings.ReplaceAll(text, "\n", " ")
			if text != "" {
				return text
			}
		}
	}
	return ""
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

// getAggregatedPath returns aggregated relative path of the package within the module, using 'root' for the base directory.
func getAggregatedPath(pkgPath string, moduleName string, aggregationDepth int) string {
	relPath := strings.TrimPrefix(pkgPath, moduleName+"/")
	if pkgPath == moduleName {
		return "root"
	}

	if aggregationDepth == 0 {
		return relPath
	}

	parts := strings.Split(relPath, "/")
	if len(parts) > aggregationDepth {
		return strings.Join(parts[:aggregationDepth], "/")
	}
	return relPath
}

// getPathInModule returns relative path of the package within the module, using 'root' for the base directory.
func getPathInModule(pkgPath string, moduleName string) string {
	return getAggregatedPath(pkgPath, moduleName, 0)
}

// deriveName takes the last part of the path to use as a display name.
func deriveName(path string) string {
	if path == "root" {
		return "root"
	}
	parts := strings.Split(path, "/")
	return parts[len(parts)-1]
}
