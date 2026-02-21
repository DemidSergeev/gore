package parser

import (
	"slices"
	"strings"

	"github.com/DemidSergeev/gore/internal/model"
	"golang.org/x/tools/go/packages"
)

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

			if fromComp.ID == toComp.ID {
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

	slices.SortStableFunc(
		relations,
		func(a model.Relation, b model.Relation) int {
			res := strings.Compare(a.From.ID, b.From.ID)
			if res == 0 {
				return strings.Compare(a.To.ID, b.To.ID)
			}
			return res
		},
	)
	return relations
}
