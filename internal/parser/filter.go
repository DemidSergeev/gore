package parser

import (
	"go/ast"
	"slices"

	"golang.org/x/tools/go/packages"
)

func filterPkgs(pkgs []*packages.Package, ignoredPkgNames []string) []*packages.Package {
	var filteredPkgs []*packages.Package
	for _, pkg := range pkgs {
		if !slices.Contains(ignoredPkgNames, pkg.Name) {
			filteredPkgs = append(filteredPkgs, pkg)
		}
	}

	return filteredPkgs
}

func filterFiles(files []*ast.File, ignoredFileNames []string) []*ast.File {
	var filteredFiles []*ast.File
	for _, file := range files {
		if !slices.Contains(ignoredFileNames, file.Name.Name) {
			filteredFiles = append(filteredFiles, file)
		}
	}

	return filteredFiles
}
