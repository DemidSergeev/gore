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
	Name         string
	Description  string
	Technology   string
	Properties   map[string]string
	IsAggregated bool
}

func resolveElements(analysisResult map[string]PkgAnalysis, mainModuleName string, cfg config.ResolverConfig) map[string]ResolvedElement {
	elements := make(map[string]ResolvedElement)

	for pkgPath, analysis := range analysisResult {
		if analysis.IsMain {
			buildInternalElement(pkgPath, analysis, mainModuleName, elements, cfg)
		}
		for _, impPath := range analysis.ActiveImports {
			if meta, ok := findDependency(impPath); ok {
				buildExternalElement(impPath, meta, elements)
			}

		}
	}
	return elements
}

func buildInternalElement(pkgPath string, analysis PkgAnalysis, mainModuleName string, elements map[string]ResolvedElement, cfg config.ResolverConfig) {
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
}

func buildExternalElement(impPath string, meta DependencyMetadata, elements map[string]ResolvedElement) {
	if _, exists := elements[impPath]; exists {
		return
	}

	element := ResolvedElement{
		ID:          model.Sanitize(meta.Name),
		C4Level:     meta.C4Level,
		Name:        meta.Name,
		Technology:  meta.Technology,
		Description: string(meta.Category),
		Properties:  make(map[string]string),
	}

	elements[impPath] = element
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

	return fmt.Sprintf("Aggregated Component %q", pkgPath)

	// TODO: move to another method to fill properties
	// if hasAnyDoc(details) {
	// 	comp.Properties = aggregatedComponentProperties(details)
	// }
}

func updateProperties(relPath string, doc string, element *ResolvedElement) {
	key := fmt.Sprintf("Package: %s", deriveName(relPath))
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

// deriveName takes the last part of the sanitized path to use as a display name.
func deriveName(path string) string {
	if path == "root" {
		return "root"
	}
	parts := strings.Split(path, "/")
	return parts[len(parts)-1]
}
