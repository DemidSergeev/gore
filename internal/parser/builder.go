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

// creates target software system
func makeMainSoftwareSystem(cfg config.BuilderConfig) model.SoftwareSystem {
	mainSystem := model.SoftwareSystem{
		Element: model.Element{
			ID:          "main_system",
			Name:        cfg.SystemName,
			Description: "Target Software System",
		},
	}
	return mainSystem
}

// creates target app container
func makeAppContainer() model.Container {
	appContainer := model.Container{
		Element: model.Element{
			ID:          "api_app",
			Name:        "Go Application",
			Technology:  "Go",
			Description: "Main application containing business logic",
		},
		IsExternal: false,
	}
	return appContainer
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
				Element:    element,
				Properties: el.Properties,
			})
		case LevelContainer:
			logger.Log.Debug("new C4 container", "name", el.Name, "description", el.Description)
			containers = append(containers, model.Container{
				Element:    element,
				IsExternal: true,
			})
		case LevelSoftwareSystem:
			logger.Log.Debug("new C4 software system", "name", el.Name, "description", el.Description)
			systems = append(systems, model.SoftwareSystem{
				Element:    element,
				IsExternal: true,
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

// buildRelations constructs a list of unique C4 relations by mapping Go package imports
// to resolved element IDs. It filters out self-loops caused by package aggregation.
func buildRelations(analysisResults map[string]PkgAnalysis, pkgToID map[string]string) []model.Relation {
	var relations []model.Relation

	// relationCheck prevents duplicate arrows between the same C4 elements.
	// This is common when multiple packages in an aggregated component
	// depend on the same external system or another component.
	relationCheck := make(map[string]bool)

	// Iterate through all analyzed internal packages.
	for pkgPath, analysis := range analysisResults {

		// Map the source package path to its C4 Element ID.
		fromID, ok := pkgToID[pkgPath]
		if !ok {
			continue
		}

		// Check only active imports identified during the AST analysis phase.
		for _, impPath := range analysis.ActiveImports {

			// Map the imported package path to its C4 Element ID.
			toID, ok := pkgToID[impPath]
			if !ok {
				continue
			}

			// Aggregation Rule: If both packages are collapsed into the same
			// C4 element, we do not draw a relationship arrow (internal dependency).
			if fromID == toID {
				logger.Log.Debug("skipping internal dependency (self-loop)", "element", fromID)
				continue
			}

			// Uniqueness Rule: Only one arrow between any two elements.
			relKey := fromID + "->" + toID
			if !relationCheck[relKey] {
				relations = append(relations, model.Relation{
					FromID:      fromID,
					ToID:        toID,
					Description: "Uses",
					Technology:  "Go",
				})
				relationCheck[relKey] = true
			}
		}
	}

	// Sort relations by FromID, then ToID to ensure the generated Structurizr DSL
	// is deterministic and stable for version control (Git).
	slices.SortStableFunc(relations, func(a, b model.Relation) int {
		if res := strings.Compare(a.FromID, b.FromID); res != 0 {
			return res
		}
		return strings.Compare(a.ToID, b.ToID)
	})

	logger.Log.Debug("created C4 relations", "count", len(relations))
	return relations
}
