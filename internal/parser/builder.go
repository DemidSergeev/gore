package parser

import (
	"slices"
	"strings"

	"github.com/DemidSergeev/gore/internal/config"
	"github.com/DemidSergeev/gore/internal/logger"
	"github.com/DemidSergeev/gore/internal/model"
)

func buildModel(elements map[string]ResolvedElement, cfg config.BuilderConfig) model.Model {
	mainSystem := makeMainSoftwareSystem(cfg)
	appContainer := makeAppContainer()

	components, containers, systems := getElementsByLevel(elements)
	appContainer.Components = components

	mainSystem.Containers = append(mainSystem.Containers, appContainer)
	for _, container := range containers {
		mainSystem.Containers = append(mainSystem.Containers, container)
	}

	systems = append(systems, mainSystem)

	return model.Model{
		Systems: systems,
	}
}

func makeMainSoftwareSystem(cfg config.BuilderConfig) model.SoftwareSystem {
	return model.SoftwareSystem{
		Element: model.Element{
			ID:          "main_system",
			Name:        cfg.SystemName,
			Description: "Target Software System",
		},
	}
}

func makeAppContainer() model.Container {
	return model.Container{
		Element: model.Element{
			ID:          "api_app",
			Name:        "Go Application",
			Technology:  "Go",
			Description: "Main application containing business logic",
		},
		IsExternal: false,
	}
}

func getElementsByLevel(elements map[string]ResolvedElement) ([]model.Component, []model.Container, []model.SoftwareSystem) {
	var components []model.Component
	var containers []model.Container
	var systems []model.SoftwareSystem

	for _, el := range elements {
		tags := []string{string(el.C4Level)}
		if el.Category != "" {
			tags = append(tags, string(el.Category))
		}
		if el.IsExternal {
			tags = append(tags, "External")
		}

		element := model.Element{
			ID:          el.ID,
			Name:        el.Name,
			Description: el.Description,
			Technology:  el.Technology,
			Tags:        tags,
		}

		switch el.C4Level {
		case LevelComponent:
			logger.Log.Debug("new C4 component", "name", el.Name, "description", el.Description)
			components = append(components, model.Component{
				Element:        element,
				Properties:     el.Properties,
				SourcePackages: el.SourcePackages,
			})

		case LevelContainer:
			logger.Log.Debug("new C4 container", "name", el.Name, "description", el.Description)
			containers = append(containers, model.Container{
				Element:    element,
				IsExternal: el.IsExternal,
			})

		case LevelSoftwareSystem:
			logger.Log.Debug("new C4 software system", "name", el.Name, "description", el.Description)
			systems = append(systems, model.SoftwareSystem{
				Element:    element,
				IsExternal: el.IsExternal,
			})
		}
	}

	slices.SortFunc(components, func(a, b model.Component) int {
		return strings.Compare(a.ID, b.ID)
	})
	slices.SortFunc(containers, func(a, b model.Container) int {
		return strings.Compare(a.ID, b.ID)
	})
	slices.SortFunc(systems, func(a, b model.SoftwareSystem) int {
		return strings.Compare(a.ID, b.ID)
	})

	return components, containers, systems
}

type relationAccumulator struct {
	fromID   string
	toID     string
	kind     model.RelationKind
	evidence []model.RelationEvidence
}

func buildRelations(
	analysisResults map[string]PkgAnalysis,
	pkgToID map[string]string,
	elements map[string]ResolvedElement,
) []model.Relation {
	accumulators := make(map[string]*relationAccumulator)

	for pkgPath, analysis := range analysisResults {
		fromID, ok := pkgToID[pkgPath]
		if !ok {
			continue
		}

		for _, dep := range analysis.Dependencies {
			toID, ok := pkgToID[dep.ImportPath]
			if !ok {
				continue
			}

			if fromID == toID {
				// logger.Log.Debug("skipping internal dependency (self-loop)", "element", fromID)
				continue
			}

			relKey := fromID + "->" + toID
			acc, exists := accumulators[relKey]
			if !exists {
				acc = &relationAccumulator{
					fromID: fromID,
					toID:   toID,
					kind:   classifyRelation(analysis, dep, pkgToID, elements),
				}
				accumulators[relKey] = acc
			}

			acc.evidence = append(acc.evidence, model.RelationEvidence{
				FromPackage: pkgPath,
				ToPackage:   dep.ImportPath,
				UsageKind:   dep.UsageKind,
				Count:       dep.Count,
			})
		}
	}

	relations := make([]model.Relation, 0, len(accumulators))
	for _, acc := range accumulators {
		relations = append(relations, model.Relation{
			ID:          model.Sanitize(acc.fromID + "__to__" + acc.toID),
			FromID:      acc.fromID,
			ToID:        acc.toID,
			Kind:        acc.kind,
			Description: relationDescription(acc.kind),
			Technology:  "Go",
			Weight:      calculateRelationWeight(acc.evidence),
			Evidence:    acc.evidence,
		})
	}

	slices.SortStableFunc(relations, func(a, b model.Relation) int {
		if res := strings.Compare(a.FromID, b.FromID); res != 0 {
			return res
		}
		return strings.Compare(a.ToID, b.ToID)
	})

	logger.Log.Debug("created C4 relations", "count", len(relations))
	return relations
}

func classifyRelation(
	analysis PkgAnalysis,
	dep PkgDependency,
	pkgToID map[string]string,
	elements map[string]ResolvedElement,
) model.RelationKind {
	toID, ok := pkgToID[dep.ImportPath]
	if ok {
		if target, exists := elements[toID]; exists && target.IsExternal {
			return model.RelationExternal
		}
	}

	if isSupportDependency(dep.ImportPath) {
		return model.RelationSupport
	}

	if analysis.IsCommand {
		return model.RelationEntrypoint
	}

	return model.RelationInternal
}

func calculateRelationWeight(evidence []model.RelationEvidence) int {
	return len(evidence)
}

func relationDescription(kind model.RelationKind) string {
	switch kind {
	case model.RelationEntrypoint:
		return "Starts"
	case model.RelationExternal:
		return "Uses"
	case model.RelationSupport:
		return "Uses support package"
	default:
		return "Uses"
	}
}

func isSupportDependency(path string) bool {
	supportParts := []string{
		"/config",
		"/configs",
		"/options",
		"/metrics",
		"/util",
		"/utils",
		"/log",
		"/logging",
		"/feature",
		"/features",
	}

	for _, part := range supportParts {
		if strings.Contains(path, part) {
			return true
		}
	}

	return false
}
