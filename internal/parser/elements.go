package parser

import (
	"fmt"
	"go/ast"
	"slices"
	"strings"

	"github.com/DemidSergeev/gore/internal/config"
	"github.com/DemidSergeev/gore/internal/model"
	"golang.org/x/tools/go/packages"
)

type parseResult struct {
	components     []model.Component
	containers     []model.Container
	systems        []model.SoftwareSystem
	fullElementMap map[string]string // PkgPath -> Element ID (for relations)
}

type pkgDetails struct {
	relPath string
	doc     string
}

// buildElements identifies internal and external packages and converts them into model elements.
func buildElements(pkgs []*packages.Package, mainModule string, cfg config.ParserConfig) parseResult {
	res := parseResult{
		fullElementMap: make(map[string]string),
	}

	aggregatedComponentMap := make(map[string]*model.Component)
	aggregatedComponentContent := make(map[string][]pkgDetails)

	processedExternalElements := make(map[string]string) // prevent external element duplicates

	filteredPkgs := filterPkgs(pkgs, cfg.IgnoredPkgNames)
	for _, pkg := range filteredPkgs {
		// NOTE: temporary solution. Will move to filterPkgs later
		if strings.HasSuffix(pkg.Name, "_test") {
			continue
		}

		if isFromModule(pkg.PkgPath, mainModule) {
			buildInternalElement(pkg, mainModule, cfg, aggregatedComponentMap, aggregatedComponentContent, &res)
		}

		// Build external elements based on imports
		filteredFiles := filterFiles(pkg.Syntax, cfg.IgnoredFileNames)
		for _, file := range filteredFiles {
			for impPath := range pkg.Imports {
				if meta, ok := findDependency(impPath); ok {
					if isActiveDependency(file, impPath) {
						buildExternalElement(processedExternalElements, impPath, &res, meta)
					}
				}
			}
		}
	}

	fillDescriptions(aggregatedComponentContent, aggregatedComponentMap)

	for _, c := range aggregatedComponentMap {
		res.components = append(res.components, *c)
	}
	slices.SortFunc(res.systems, func(a model.SoftwareSystem, b model.SoftwareSystem) int { return strings.Compare(a.ID, b.ID) })
	slices.SortFunc(res.containers, func(a model.Container, b model.Container) int { return strings.Compare(a.ID, b.ID) })
	slices.SortFunc(res.components, func(a model.Component, b model.Component) int { return strings.Compare(a.ID, b.ID) })

	return res
}

// isActiveDependency проверяет, используется ли пакет "активно" (вызовы или создание структур)
func isActiveDependency(f *ast.File, pkgPath string) bool {
	// 1. Находим локальный алиас пакета в этом файле
	alias := getPackageAlias(f, pkgPath)
	if alias == "" {
		return false
	}

	isActive := false

	// 2. Инспектируем дерево на наличие вызовов или инициализаций
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CallExpr:
			// Проверяем вызовы: alias.Method()
			if sel, ok := x.Fun.(*ast.SelectorExpr); ok {
				if ident, ok := sel.X.(*ast.Ident); ok && ident.Name == alias {
					isActive = true
					return false
				}
			}
		case *ast.CompositeLit:
			// Проверяем создание структур: alias.Struct{...}
			if sel, ok := x.Type.(*ast.SelectorExpr); ok {
				if ident, ok := sel.X.(*ast.Ident); ok && ident.Name == alias {
					isActive = true
					return false
				}
			}
		}
		return true
	})

	return isActive
}

func getPackageAlias(f *ast.File, pkgPath string) string {
	alias := ""
	for _, imp := range f.Imports {
		path := strings.Trim(imp.Path.Value, "\"")
		if path == pkgPath {
			if imp.Name != nil {
				alias = imp.Name.Name
			} else {
				// Стандартный алиас — последняя часть пути (net/http -> http)
				parts := strings.Split(path, "/")
				alias = parts[len(parts)-1]
			}
			break
		}
	}
	return alias
}

func buildInternalElement(pkg *packages.Package, mainModule string, cfg config.ParserConfig, aggregatedComponentMap map[string]*model.Component, aggregatedComponentContent map[string][]pkgDetails, res *parseResult) {
	aggrPath := model.Sanitize(getAggregatedPath(pkg.PkgPath, mainModule, cfg.AggregationDepth))
	relPath := getPathInModule(pkg.PkgPath, mainModule)

	comp, exists := aggregatedComponentMap[aggrPath]
	if !exists {
		comp = &model.Component{
			Element:    model.Element{ID: aggrPath, Name: deriveName(aggrPath)},
			Properties: make(map[string]string),
		}
		aggregatedComponentMap[aggrPath] = comp
	}

	aggregatedComponentContent[aggrPath] = append(aggregatedComponentContent[aggrPath], pkgDetails{
		relPath: relPath,
		doc:     extractPackageDoc(pkg),
	})

	res.fullElementMap[pkg.PkgPath] = aggrPath
}

func buildExternalElement(processedExternalElements map[string]string, impPath string, res *parseResult, meta DependencyMetadata) {
	if extElemID, processed := processedExternalElements[impPath]; processed {
		res.fullElementMap[impPath] = extElemID
		return
	}

	extElemID := model.Sanitize(meta.Name)
	res.fullElementMap[impPath] = extElemID
	processedExternalElements[impPath] = extElemID

	element := model.Element{
		ID:          extElemID,
		Name:        meta.Name,
		Technology:  meta.Technology,
		Description: string(meta.Category),
	}

	switch meta.Level {
	case LevelContainer:
		res.containers = append(res.containers, model.Container{
			Element:    element,
			IsExternal: true,
		})
	case LevelSoftwareSystem:
		res.systems = append(res.systems, model.SoftwareSystem{
			Element: element,
		})
	}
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

// creates target software system
func makeMainSoftwareSystem(cfg config.Config) model.SoftwareSystem {
	mainSystem := model.SoftwareSystem{
		Element: model.Element{
			ID:          "main_system",
			Name:        cfg.Generator.SystemName,
			Description: "Target Software System",
		},
	}
	return mainSystem
}

// creates target app container
func makeAppContainer(result parseResult) model.Container {
	appContainer := model.Container{
		Element: model.Element{
			ID:          "api_app",
			Name:        "Go Application",
			Technology:  "Go",
			Description: "Main application containing business logic",
		},
		Components: result.components,
	}
	return appContainer
}
