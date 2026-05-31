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
	Name           string
	Description    string
	Technology     string
	Properties     map[string]string
	IsAggregated   bool
	SourcePackages []string
	IsExternal     bool
}

type ResolveResult struct {
	Elements map[string]ResolvedElement
	PkgToID  map[string]string
}

func resolveElements(analysisResult map[string]PkgAnalysis, cfg config.ResolverConfig) ResolveResult {
	logger.Log.Info("starting elements resolving")

	res := ResolveResult{
		Elements: make(map[string]ResolvedElement),
		PkgToID:  make(map[string]string),
	}

	internal_cnt := 0
	external_cnt := 0

	for pkgPath, analysis := range analysisResult {
		if analysis.IsMainModule {
			aggrID := buildInternalElement(pkgPath, analysis, res.Elements, cfg)
			res.PkgToID[pkgPath] = aggrID
			internal_cnt++
		}

		for _, dep := range analysis.Dependencies {
			if meta, ok := findDependency(dep.ImportPath); ok {
				id := buildExternalElement(dep.ImportPath, meta, res.Elements)
				res.PkgToID[dep.ImportPath] = id
				external_cnt++
			}
		}
	}

	logger.Log.Info("identified elements", "internal", internal_cnt, "external", external_cnt)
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
		element = makeComponent(id, analysis.Doc, isAggregated, cfg.NameDepth, cfg.MaxDescriptionLength)
	}

	updateProperties(model.Sanitize(pkgPath), analysis.Doc, &element)
	addSourcePackage(pkgPath, &element)

	elements[id] = element

	return id
}

func buildExternalElement(impPath string, meta DependencyMetadata, elements map[string]ResolvedElement) string {
	id := model.Sanitize(meta.Name)

	if element, exists := elements[id]; exists {
		addSourcePackage(impPath, &element)
		elements[id] = element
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
		ID:             id,
		C4Level:        meta.Level,
		Category:       meta.Category,
		Name:           meta.Name,
		Technology:     meta.Technology,
		Description:    string(meta.Category),
		Properties:     make(map[string]string),
		IsAggregated:   false,
		SourcePackages: []string{impPath},
		IsExternal:     true,
	}

	elements[id] = element
	return id
}

func makeComponent(pkgPath string, doc string, isAggregated bool, nameDepth int, maxDescriptionLength int) ResolvedElement {
	name := deriveName(pkgPath, nameDepth)
	description := getDescription(pkgPath, doc, isAggregated, maxDescriptionLength)

	logger.Log.Debug(
		"creating internal component",
		"pkg", pkgPath,
		"c4_level", LevelComponent,
		"name", name,
		"description", description,
		"is_aggregated", isAggregated,
	)

	return ResolvedElement{
		ID:             pkgPath,
		C4Level:        LevelComponent,
		Name:           name,
		Description:    description,
		Technology:     "",
		Properties:     make(map[string]string),
		IsAggregated:   isAggregated,
		SourcePackages: []string{},
		IsExternal:     false,
	}
}

func getDescription(pkgPath string, doc string, isAggregated bool, maxDescriptionLength int) string {
	var description string

	if !isAggregated {
		if doc != "" {
			description = doc
		} else {
			description = "Go Package: " + deriveName(pkgPath, 2)
		}
	} else {
		description = fmt.Sprintf("Aggregated Component %q", deriveName(pkgPath, 1))
	}

	return shortenDescription(description, maxDescriptionLength)
}

func shortenDescription(description string, maxLength int) string {
	description = strings.TrimSpace(description)
	description = strings.Join(strings.Fields(description), " ")

	if maxLength <= 0 || len(description) <= maxLength {
		return description
	}

	if maxLength <= 3 {
		return description[:maxLength]
	}

	return strings.TrimSpace(description[:maxLength-3]) + "..."
}

func updateProperties(pkgPath string, doc string, element *ResolvedElement) {
	if doc == "" {
		doc = "No description provided"
	}

	key := fmt.Sprintf("Package: %s", deriveName(pkgPath, 2))
	element.Properties[key] = doc
}

func addSourcePackage(pkgPath string, element *ResolvedElement) {
	for _, existing := range element.SourcePackages {
		if existing == pkgPath {
			return
		}
	}

	element.SourcePackages = append(element.SourcePackages, pkgPath)
}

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

func deriveName(path string, n int) string {
	parts := strings.Split(path, "_")

	if len(parts) == 0 {
		return "unknown"
	}

	start := len(parts) - n
	if start < 0 {
		start = 0
	}

	return strings.Join(parts[start:], "/")
}
