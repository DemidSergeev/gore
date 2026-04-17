package parser

import (
	"fmt"
	"strings"

	"github.com/DemidSergeev/gore/internal/config"
	"github.com/DemidSergeev/gore/internal/model"
)

type ResolvedElement struct {
	ID string
	C4Level
	Category
	Name         string
	Description  string
	Technology   string
	Properties   map[string]string
	IsAggregated bool
}

type ResolveResult struct {
	Elements map[string]ResolvedElement
	PkgToID  map[string]string
}

func resolveElements(analysisResult map[string]PkgAnalysis, mainModuleName string, cfg config.ResolverConfig) ResolveResult {
	res := ResolveResult{
		Elements: make(map[string]ResolvedElement),
		PkgToID:  make(map[string]string),
	}

	for pkgPath, analysis := range analysisResult {
		if analysis.IsMain {
			aggrPath := buildInternalElement(pkgPath, analysis, mainModuleName, res.Elements, cfg)
			res.PkgToID[pkgPath] = aggrPath
		}
		for _, impPath := range analysis.ActiveImports {
			if meta, ok := findDependency(impPath); ok {
				id := buildExternalElement(impPath, meta, res.Elements)
				res.PkgToID[impPath] = id
			}

		}
	}
	return res
}

func buildInternalElement(pkgPath string, analysis PkgAnalysis, mainModuleName string, elements map[string]ResolvedElement, cfg config.ResolverConfig) string {
	aggrPath := getAggregatedPath(pkgPath, cfg.AggregationDepth)
	isAggregated := aggrPath != pkgPath

	id := model.Sanitize(aggrPath)
	var element ResolvedElement
	if el, exists := elements[id]; exists {
		element = el
	} else {
		element = makeComponent(id, analysis.Doc, isAggregated)
	}

	updateProperties(model.Sanitize(pkgPath), analysis.Doc, &element)
	elements[id] = element

	return id
}

func buildExternalElement(impPath string, meta DependencyMetadata, elements map[string]ResolvedElement) string {
	id := model.Sanitize(meta.Name)
	if _, exists := elements[impPath]; exists {
		return id
	}

	element := ResolvedElement{
		ID:          id,
		C4Level:     meta.C4Level,
		Category:    meta.Category,
		Name:        meta.Name,
		Technology:  meta.Technology,
		Description: string(meta.Category),
		Properties:  make(map[string]string),
	}

	elements[impPath] = element
	return id
}

func makeComponent(pkgPath string, doc string, isAggregated bool) ResolvedElement {
	return ResolvedElement{
		ID:           pkgPath,
		C4Level:      LevelComponent,
		Name:         deriveName(pkgPath, 1),
		Description:  getDescription(pkgPath, doc, isAggregated),
		Technology:   "",
		Properties:   make(map[string]string),
		IsAggregated: isAggregated,
	}
}

func getDescription(pkgPath string, doc string, isAggregated bool) string {
	if !isAggregated {
		if doc != "" {
			return doc
		} else {
			return "Go Package: " + deriveName(pkgPath, 2)
		}
	}

	return fmt.Sprintf("Aggregated Component %q", deriveName(pkgPath, 1))

	// TODO: move to another method to fill properties
	// if hasAnyDoc(details) {
	// 	comp.Properties = aggregatedComponentProperties(details)
	// }
}

func updateProperties(pkgPath string, doc string, element *ResolvedElement) {
	if doc == "" {
		doc = "No description provided"
	}
	key := fmt.Sprintf("Package: %s", deriveName(pkgPath, 2))
	element.Properties[key] = doc
}

// getAggregatedPath returns aggregated path of the package.
func getAggregatedPath(pkgPath string, aggregationDepth int) string {
	if aggregationDepth == 0 {
		return pkgPath
	}

	parts := strings.Split(pkgPath, "/")
	if len(parts) > aggregationDepth {
		return strings.Join(parts[:aggregationDepth], "/")
	}
	return pkgPath
}

// deriveName takes n last parts of the sanitized path to use as a display name.
func deriveName(path string, n int) string {
	if path == "root" {
		return "root"
	}
	parts := strings.Split(path, "_")
	return strings.Join(parts[len(parts)-n:], "/")
}
