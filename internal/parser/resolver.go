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
	relPath := strings.TrimPrefix(pkgPath, mainModuleName+"/")
	isAggregated := relPath != aggrPath

	var element ResolvedElement
	if el, exists := elements[aggrPath]; exists {
		element = el
	} else {
		element = makeComponent(aggrPath, analysis.Doc, isAggregated)
	}

	updateProperties(relPath, analysis.Doc, &element)
	elements[aggrPath] = element

	return aggrPath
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
		ID:           model.Sanitize(pkgPath),
		C4Level:      LevelComponent,
		Name:         deriveName(pkgPath),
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
			return "Go Package: " + pkgPath
		}
	}

	return fmt.Sprintf("Aggregated Component %q", deriveName(pkgPath))

	// TODO: move to another method to fill properties
	// if hasAnyDoc(details) {
	// 	comp.Properties = aggregatedComponentProperties(details)
	// }
}

func updateProperties(relPath string, doc string, element *ResolvedElement) {
	if doc == "" {
		doc = "No description provided"
	}
	key := fmt.Sprintf("Package: %s", deriveName(relPath))
	element.Properties[key] = doc
}

// getAggregatedPath returns aggregated path of the package.
func getAggregatedPath(pkgPath string, aggregationDepth int) string {
	if aggregationDepth == 0 {
		return model.Sanitize(pkgPath)
	}

	parts := strings.Split(pkgPath, "/")
	if len(parts) > aggregationDepth {
		return model.Sanitize(strings.Join(parts[:aggregationDepth], "/"))
	}
	return model.Sanitize(pkgPath)
}

// deriveName takes the last part of the sanitized path to use as a display name.
func deriveName(path string) string {
	if path == "root" {
		return "root"
	}
	parts := strings.Split(path, "_")
	return parts[len(parts)-1]
}
