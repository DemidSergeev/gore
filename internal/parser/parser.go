package parser

import (
	"fmt"
	"log"
	"strings"

	"github.com/DemidSergeev/gore/internal/model"
	"golang.org/x/tools/go/packages"
)

// Parse project at `dir` into Model
func Parse(dir string) (m model.Model) {
	cfg := &packages.Config{
		Mode: packages.NeedName | packages.NeedImports | packages.NeedDeps | packages.NeedFiles | packages.NeedModule,
		Dir:  dir,
	}

	pkgs, err := packages.Load(cfg, "./...")
	if err != nil {
		log.Fatalf("Error: load packages: %v", err)
	}

	mainModuleName, err := getMainModuleName(pkgs)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	fmt.Printf("Module name: %s\n", mainModuleName)

	for _, pkg := range pkgs {
		if isFromModule(pkg.PkgPath, mainModuleName) {
			component := model.Component{
				ID:          pkg.PkgPath,
				Name:        pkg.Name,
				Description: "",
			}
			m.Components = append(m.Components, component)
			for impPath, impPkg := range pkg.Imports {
				if isFromModule(impPath, mainModuleName) {
					to := model.Component{
						ID:          impPkg.ID,
						Name:        impPkg.Name,
						Description: "",
					}
					relation := model.Relation{
						From:        &component,
						To:          &to,
						Description: "",
					}
					m.Relations = append(m.Relations, relation)
				}
			}
		}
	}

	return m
}

func getMainModuleName(pkgs []*packages.Package) (string, error) {
	for _, pkg := range pkgs {
		if pkg.Module != nil && pkg.Module.Main {
			return pkg.Module.Path, nil
		}
	}
	return "", fmt.Errorf("can't get main module name")
}

func isFromModule(pkgPath string, moduleName string) bool {
	return strings.HasPrefix(pkgPath, moduleName)
}
