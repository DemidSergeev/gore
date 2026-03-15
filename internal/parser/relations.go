package parser

import (
	"slices"
	"strings"

	"github.com/DemidSergeev/gore/internal/model"
	"golang.org/x/tools/go/packages"
)

// buildRelations establishes dependencies between elements based on element map.
// The element map contains mappings for both internal components and detected external elements.
func buildRelations(pkgs []*packages.Package, elementMap map[string]string) []model.Relation {
	var relations []model.Relation
	relationCheck := make(map[string]bool)

	for _, pkg := range pkgs {
		fromID, ok := elementMap[pkg.PkgPath]
		if !ok {
			continue
		}

		activeImports := getActiveImports(pkg)

		for impPath := range activeImports {
			toID, ok := elementMap[impPath]
			if !ok {
				continue
			}

			if fromID == toID {
				continue
			}

			relKey := fromID + "->" + toID
			if !relationCheck[relKey] {
				relations = append(relations, model.Relation{
					FromID:      fromID,
					ToID:        toID,
					Description: "Uses",
					Technology:  "Code",
				})
				relationCheck[relKey] = true
			}
		}
	}

	slices.SortStableFunc(relations, func(a, b model.Relation) int {
		if res := strings.Compare(a.FromID, b.FromID); res != 0 {
			return res
		}
		return strings.Compare(a.ToID, b.ToID)
	})

	return relations
}
