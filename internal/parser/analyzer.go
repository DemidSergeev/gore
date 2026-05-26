package parser

import (
	"go/ast"
	"strings"

	"github.com/DemidSergeev/gore/internal/logger"
	"github.com/DemidSergeev/gore/internal/model"
	"golang.org/x/tools/go/packages"
)

type PkgAnalysis struct {
	PkgPath      string
	Name         string
	Doc          string
	IsMainModule bool
	IsCommand    bool
	Dependencies []PkgDependency
}

type PkgDependency struct {
	ImportPath string
	UsageKind  model.UsageKind
	FilePath   string
	Count      int
}

func analyzePkgs(pkgs []DiscoveredPackage) map[string]PkgAnalysis {
	logger.Log.Info("starting package analysis", "count", len(pkgs))

	analysisResults := make(map[string]PkgAnalysis, len(pkgs))
	for _, pkg := range pkgs {
		analysisResults[pkg.PkgPath] = analyzePkg(pkg)
	}

	return analysisResults
}

func analyzePkg(pkg DiscoveredPackage) PkgAnalysis {
	return PkgAnalysis{
		PkgPath:      pkg.PkgPath,
		Name:         pkg.Name,
		Doc:          extractPackageDoc(pkg.Package),
		IsMainModule: pkg.IsMainModule,
		IsCommand:    pkg.IsCommand,
		Dependencies: extractDependencies(pkg),
	}
}

func extractDependencies(pkg DiscoveredPackage) []PkgDependency {
	var dependencies []PkgDependency

	for i, file := range pkg.Package.Syntax {
		filePath := ""
		if i < len(pkg.Package.GoFiles) {
			filePath = pkg.Package.GoFiles[i]
		}

		for _, imp := range file.Imports {
			impPath := strings.Trim(imp.Path.Value, "\"")

			usageKind, count := detectDependencyUsage(file, impPath)

			if _, isExternal := findDependency(impPath); isExternal {
				if count == 0 {
					continue
				}
			}

			if count == 0 {
				usageKind = model.UsageImportOnly
				count = 1
			}

			dependencies = append(dependencies, PkgDependency{
				ImportPath: impPath,
				UsageKind:  usageKind,
				FilePath:   filePath,
				Count:      count,
			})
		}
	}

	return dependencies
}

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

func detectDependencyUsage(f *ast.File, impPath string) (model.UsageKind, int) {
	alias := getPackageAlias(f, impPath)
	if alias == "" {
		return model.UsageImportOnly, 0
	}

	usageKind := model.UsageImportOnly
	count := 0

	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CallExpr:
			if isSelectorOfAlias(x.Fun, alias) {
				count++
				usageKind = model.UsageFunctionCall
			}

		case *ast.CompositeLit:
			if isSelectorOfAlias(x.Type, alias) {
				count++
				if usageKind != model.UsageFunctionCall {
					usageKind = model.UsageCompositeLit
				}
			}

		case *ast.SelectorExpr:
			if ident, ok := x.X.(*ast.Ident); ok && ident.Name == alias {
				count++
				if usageKind == model.UsageImportOnly {
					usageKind = model.UsageTypeReference
				}
			}
		}

		return true
	})

	return usageKind, count
}

func isSelectorOfAlias(expr ast.Expr, alias string) bool {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return false
	}

	ident, ok := sel.X.(*ast.Ident)
	return ok && ident.Name == alias
}

func getPackageAlias(f *ast.File, pkgPath string) string {
	alias := ""
	for _, imp := range f.Imports {
		path := strings.Trim(imp.Path.Value, "\"")
		if path == pkgPath {
			if imp.Name != nil {
				alias = imp.Name.Name
			} else {
				parts := strings.Split(path, "/")
				alias = parts[len(parts)-1]
			}
			break
		}
	}
	return alias
}
