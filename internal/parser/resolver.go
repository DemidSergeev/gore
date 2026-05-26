package parser

import (
	"fmt"
	"strings"

	"github.com/DemidSergeev/gore/internal/config"
	"github.com/DemidSergeev/gore/internal/logger"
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

func resolveElements(analysisResult map[string]PkgAnalysis, cfg config.ResolverConfig) ResolveResult {
	res := ResolveResult{
		Elements: make(map[string]ResolvedElement),
		PkgToID:  make(map[string]string),
	}

	for pkgPath, analysis := range analysisResult {
		if analysis.IsMain {
			aggrPath := buildInternalElement(pkgPath, analysis, res.Elements, cfg)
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

func buildInternalElement(pkgPath string, analysis PkgAnalysis, elements map[string]ResolvedElement, cfg config.ResolverConfig) string {
	aggrPath := getAggregatedPath(pkgPath, cfg.AggregationDepthMap)
	isAggregated := aggrPath != pkgPath

	id := model.Sanitize(aggrPath)
	var element ResolvedElement
	if el, exists := elements[id]; exists {
		element = el
	} else {
		element = makeComponent(id, analysis.Doc, isAggregated, cfg.NameDepth)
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

	logger.Log.Debug(
		"creating external element",
		"pkg", impPath,
		"c4_level", meta.Level,
		"name", meta.Name,
		"description", string(meta.Category),
	)
	element := ResolvedElement{
		ID:          id,
		C4Level:     meta.Level,
		Category:    meta.Category,
		Name:        meta.Name,
		Technology:  meta.Technology,
		Description: string(meta.Category),
		Properties:  make(map[string]string),
	}

	elements[impPath] = element
	return id
}

func makeComponent(pkgPath string, doc string, isAggregated bool, nameDepth int) ResolvedElement {
	name := deriveName(pkgPath, nameDepth)
	description := getDescription(pkgPath, doc, isAggregated)

	logger.Log.Debug(
		"creating internal component",
		"pkg", pkgPath,
		"c4_level", LevelComponent,
		"name", name,
		"description", description,
		"is_aggregated", isAggregated,
	)

	return ResolvedElement{
		ID:           pkgPath,
		C4Level:      LevelComponent,
		Name:         name,
		Description:  description,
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
}

func updateProperties(pkgPath string, doc string, element *ResolvedElement) {
	if doc == "" {
		doc = "No description provided"
	}
	key := fmt.Sprintf("Package: %s", deriveName(pkgPath, 2))
	element.Properties[key] = doc
}

// getAggregatedPath returns aggregated path of the package.
func getAggregatedPath(pkgPath string, aggregationDepthMap map[string]int) string {
	for str, aggregationDepth := range aggregationDepthMap {
		if strings.Contains(pkgPath, str) {
			logger.Log.Debug("matched", "pkg", pkgPath, "str", str, "aggr", aggregationDepth)
			if aggregationDepth == 0 {
				return pkgPath
			}

			parts := strings.Split(pkgPath, "/")
			if len(parts) > aggregationDepth {
				return strings.Join(parts[:aggregationDepth], "/")
			}
			return pkgPath
		}
	}

	aggregationDepth := aggregationDepthMap["default"]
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
	parts := strings.Split(path, "_")

	// If path is empty or n is invalid, handle gracefully
	if len(parts) == 0 {
		return "unknown"
	}

	// If n is larger than the number of parts, we take everything we have
	start := len(parts) - n
	if start < 0 {
		start = 0
	}

	return strings.Join(parts[start:], "/")
}
