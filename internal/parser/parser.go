package parser

import (
	"fmt"
	"log"
	"strings"

	"github.com/DemidSergeev/gore/internal/model"
	"golang.org/x/tools/go/packages"
)

// Parse project at `dir` into Model
func Parse(dir string) model.Model {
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

	// for _, pkg := range pkgs {
	// 	fmt.Printf("Package found: Name=%q\tPath=%q\n", pkg.Name, pkg.PkgPath)
	// 	getComponentName(pkg.PkgPath, pkg.Name, mainModuleName)
	// 	if strings.HasPrefix(pkg.PkgPath, mainModuleName) {
	// 		fmt.Println("Type: internal")
	// 	}
	// 	for impPath := range pkg.Imports {
	// 		fmt.Printf("  -> imports: %q\n", impPath)
	// 	}
	// }

	return model.Model{}
}

func getMainModuleName(pkgs []*packages.Package) (string, error) {
	for _, pkg := range pkgs {
		if pkg.Module != nil && pkg.Module.Main {
			return pkg.Module.Path, nil
		}
	}
	return "", fmt.Errorf("can't get main module name")
}

func getComponentName(pkgPath string, pkgName string, moduleName string) {
	trimmedPkgPath := strings.TrimPrefix(pkgPath, moduleName+"/")

	fmt.Printf("TrimmedPkgPath=%q\n", trimmedPkgPath)
}
