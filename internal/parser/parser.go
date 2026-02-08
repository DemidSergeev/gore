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
		Mode: packages.NeedName | packages.NeedImports |
			packages.NeedDeps | packages.NeedFiles |
			packages.NeedModule | packages.NeedSyntax,
		Dir: dir,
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

	componentMap := make(map[string]*model.Component)

	for _, pkg := range pkgs {
		if isFromModule(pkg.PkgPath, mainModuleName) {
			pathInModule := getPathInModule(pkg.PkgPath, mainModuleName)

			var docText string
			for _, file := range pkg.Syntax {
				if file.Doc != nil {
					docText = strings.TrimSpace(file.Doc.Text())
					if docText != "" {
						break
					}
				}
			}

			comp := &model.Component{
				ID:          pathInModule,
				Name:        pkg.Name,
				Description: docText,
			}
			if comp.Description == "" {
				comp.Description = "Go Package: " + comp.ID
			}
			componentMap[pkg.PkgPath] = comp
			m.Components = append(m.Components, *comp)
		}
	}

	relationCheck := make(map[string]bool)
	for _, pkg := range pkgs {
		fromComp, ok := componentMap[pkg.PkgPath]
		if !ok {
			continue
		}

		for impPath := range pkg.Imports {
			if toComp, ok := componentMap[impPath]; ok {
				relKey := fromComp.ID + "->" + toComp.ID
				if !relationCheck[relKey] {
					rel := &model.Relation{
						From:        fromComp,
						To:          toComp,
						Description: "",
					}
					if rel.Description == "" {
						rel.Description = "Uses"
					}
					m.Relations = append(m.Relations, *rel)
					relationCheck[relKey] = true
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

func getPathInModule(pkgPath string, moduleName string) string {
	return strings.TrimPrefix(pkgPath, moduleName+"/")
}
