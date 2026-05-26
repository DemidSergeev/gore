package parser

import (
	"go/ast"
	"strings"

	"github.com/DemidSergeev/gore/internal/logger"
	"golang.org/x/tools/go/packages"
)

type PkgAnalysis struct {
	ActiveImports []string
	Doc           string
	IsMain        bool
}

func analyzePkgs(pkgs []*packages.Package) map[string]PkgAnalysis {
	logger.Log.Info("starting package analysis", "count", len(pkgs))
	analysisResults := make(map[string]PkgAnalysis)

	for _, pkg := range pkgs {
		analysisResults[pkg.PkgPath] = analyzePkg(pkg)
	}
	return analysisResults
}

func analyzePkg(pkg *packages.Package) PkgAnalysis {
	IsMain := false
	if pkg.Module != nil {
		IsMain = pkg.Module.Main
	}
	analysisResult := PkgAnalysis{
		ActiveImports: getActiveImports(pkg),
		Doc:           extractPackageDoc(pkg),
		IsMain:        IsMain,
	}
	return analysisResult
}

// getActiveImports анализирует файлы пакета и возвращает список путей импорта,
// которые используются активно (вызовы, инициализация).
func getActiveImports(pkg *packages.Package) []string {
	var active []string

	for _, file := range pkg.Syntax {
		// Для каждого импорта в этом файле проверяем активность
		for _, imp := range file.Imports {
			impPath := strings.Trim(imp.Path.Value, "\"")

			// Если это внешняя зависимость из реестра — проверяем её
			if _, isExternal := findDependency(impPath); isExternal {
				if isActiveDependency(file, impPath) {
					logger.Log.Debug("found active dependency", "pkg", pkg.Name, "dependency", impPath)
					active = append(active, impPath)
				}
			} else {
				// Для всех остальных (внутренних) считаем активными по умолчанию
				active = append(active, impPath)
			}
		}
	}
	return active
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

// isActiveDependency проверяет, используется ли пакет "активно" (вызовы или создание структур)
func isActiveDependency(f *ast.File, impPath string) bool {
	// 1. Находим локальный алиас пакета в этом файле
	alias := getPackageAlias(f, impPath)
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
					logger.Log.Debug("usage found via function call", "pkg", f.Name.Name, "dependency", impPath)
					isActive = true
					return false
				}
			}
		case *ast.CompositeLit:
			// Проверяем создание структур: alias.Struct{...}
			if sel, ok := x.Type.(*ast.SelectorExpr); ok {
				if ident, ok := sel.X.(*ast.Ident); ok && ident.Name == alias {
					logger.Log.Debug("usage found via struct initialization", "pkg", f.Name.Name, "dependency", impPath)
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
