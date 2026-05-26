package viewbuilder

import (
	"slices"
	"strings"

	"github.com/DemidSergeev/gore/internal/config"
	"github.com/DemidSergeev/gore/internal/logger"
	"github.com/DemidSergeev/gore/internal/model"
)

type modelIndex struct {
	elements  map[string]model.Element
	relations []model.Relation

	componentIDs []string
	containerIDs []string
	systemIDs    []string

	outgoing map[string][]model.Relation
	incoming map[string][]model.Relation
}

func BuildViews(m model.Model, cfg config.ViewConfig) ViewSet {
	index := buildIndex(m)

	views := ViewSet{
		Views: []View{
			buildSystemContextView(index, cfg.SystemContext),
			buildContainerView(index, cfg.Container),
			buildOverviewComponentView(index, cfg.Component),
		},
	}

	focusedViews := buildFocusedComponentViews(index, cfg.Component)
	views.Views = append(views.Views, focusedViews...)

	return views
}

func buildIndex(m model.Model) modelIndex {
	index := modelIndex{
		elements:     make(map[string]model.Element),
		relations:    m.Relations,
		componentIDs: []string{},
		containerIDs: []string{},
		systemIDs:    []string{},
		outgoing:     make(map[string][]model.Relation),
		incoming:     make(map[string][]model.Relation),
	}

	for _, system := range m.Systems {
		index.elements[system.ID] = system.Element
		index.systemIDs = append(index.systemIDs, system.ID)

		for _, container := range system.Containers {
			index.elements[container.ID] = container.Element
			index.containerIDs = append(index.containerIDs, container.ID)

			for _, component := range container.Components {
				index.elements[component.ID] = component.Element
				index.componentIDs = append(index.componentIDs, component.ID)
			}
		}
	}

	for _, relation := range m.Relations {
		index.outgoing[relation.FromID] = append(index.outgoing[relation.FromID], relation)
		index.incoming[relation.ToID] = append(index.incoming[relation.ToID], relation)
	}

	slices.Sort(index.componentIDs)
	slices.Sort(index.containerIDs)
	slices.Sort(index.systemIDs)

	return index
}

func buildSystemContextView(index modelIndex, cfg config.SystemContextViewConfig) View {
	view := NewSystemContextView(
		cfg.Key,
		cfg.Title,
		cfg.Description,
	)

	view.ScopeID = cfg.ScopeID
	view.ElementIDs = append(view.ElementIDs, cfg.ScopeID)

	for _, systemID := range index.systemIDs {
		if systemID != cfg.ScopeID {
			view.ElementIDs = append(view.ElementIDs, systemID)
		}
	}

	view.RelationIDs = relationIDsBetweenIncludedElements(index.relations, view.ElementIDs)

	return view
}

func buildContainerView(index modelIndex, cfg config.ContainerViewConfig) View {
	view := NewContainerView(
		cfg.Key,
		cfg.Title,
		cfg.Description,
	)

	view.ScopeID = cfg.ScopeID
	view.ElementIDs = append(view.ElementIDs, cfg.ScopeID)

	for _, containerID := range index.containerIDs {
		view.ElementIDs = append(view.ElementIDs, containerID)
	}

	view.RelationIDs = relationIDsBetweenIncludedElements(index.relations, view.ElementIDs)

	return view
}

func buildOverviewComponentView(index modelIndex, cfg config.ComponentViewConfig) View {
	view := NewComponentView(
		cfg.OverviewKey,
		cfg.OverviewTitle,
		cfg.OverviewDescription,
		cfg.ScopeID,
	)

	view.ElementIDs = selectTopComponents(index, cfg.MaxElements)
	view.RelationIDs = selectRelationsForElements(index, view.ElementIDs, cfg)

	return view
}

func buildFocusedComponentViews(index modelIndex, cfg config.ComponentViewConfig) []View {
	roots := cfg.Roots
	if len(roots) == 0 {
		roots = selectTopComponents(index, cfg.FocusViewCount)

		logger.Log.Debug(
			"no focused view roots configured, selecting automatically",
			"focus_view_count", cfg.FocusViewCount,
		)
	}

	views := make([]View, 0, len(roots))

	for _, rootID := range roots {
		if _, ok := index.elements[rootID]; !ok {
			logger.Log.Warn(
				"focused view root not found",
				"root", rootID,
			)
			continue
		}

		elementIDs := selectNeighborhood(index, rootID, cfg)

		if len(elementIDs) <= 1 {
			logger.Log.Warn(
				"focused view contains only root element",
				"root", rootID,
				"min_relation_weight", cfg.MinRelationWeight,
			)
		}

		view := NewComponentView(
			makeViewKey(rootID, cfg.KeyPrefix),
			makeViewTitle(rootID),
			cfg.FocusedDescription,
			cfg.ScopeID,
		)

		view.ElementIDs = elementIDs
		view.RelationIDs = selectRelationsForElements(index, view.ElementIDs, cfg)

		logger.Log.Debug(
			"built focused component view",
			"root", rootID,
			"elements", len(view.ElementIDs),
			"relations", len(view.RelationIDs),
		)

		views = append(views, view)
	}

	return views
}

func selectTopComponents(index modelIndex, limit int) []string {
	if limit <= 0 {
		limit = 15
	}

	type scoredComponent struct {
		id    string
		score int
	}

	scored := make([]scoredComponent, 0, len(index.componentIDs))

	for _, id := range index.componentIDs {
		score := 0

		for _, relation := range index.outgoing[id] {
			score += relation.Weight
		}

		for _, relation := range index.incoming[id] {
			score += relation.Weight
		}

		scored = append(scored, scoredComponent{
			id:    id,
			score: score,
		})
	}

	slices.SortFunc(scored, func(a, b scoredComponent) int {
		if a.score != b.score {
			return b.score - a.score
		}
		return strings.Compare(a.id, b.id)
	})

	result := make([]string, 0, min(limit, len(scored)))
	for i := 0; i < len(scored) && i < limit; i++ {
		result = append(result, scored[i].id)
	}

	slices.Sort(result)
	return result
}

func selectNeighborhood(index modelIndex, rootID string, cfg config.ComponentViewConfig) []string {
	limit := cfg.MaxElements
	if limit <= 0 {
		limit = 15
	}

	selected := map[string]bool{
		rootID: true,
	}

	candidates := make([]model.Relation, 0)
	candidates = append(candidates, index.outgoing[rootID]...)
	candidates = append(candidates, index.incoming[rootID]...)

	candidates = filterRelations(candidates, cfg)

	slices.SortFunc(candidates, func(a, b model.Relation) int {
		if a.Weight != b.Weight {
			return b.Weight - a.Weight
		}
		if a.FromID != b.FromID {
			return strings.Compare(a.FromID, b.FromID)
		}
		return strings.Compare(a.ToID, b.ToID)
	})

	for _, relation := range candidates {
		if len(selected) >= limit {
			break
		}

		if relation.FromID == rootID {
			selected[relation.ToID] = true
		}

		if relation.ToID == rootID {
			selected[relation.FromID] = true
		}
	}

	result := make([]string, 0, len(selected))
	for id := range selected {
		result = append(result, id)
	}

	slices.Sort(result)
	return result
}

func selectRelationsForElements(index modelIndex, elementIDs []string, cfg config.ComponentViewConfig) []string {
	included := make(map[string]bool, len(elementIDs))
	for _, id := range elementIDs {
		included[id] = true
	}

	candidates := make([]model.Relation, 0)

	for _, relation := range index.relations {
		if included[relation.FromID] && included[relation.ToID] {
			candidates = append(candidates, relation)
		}
	}

	candidates = filterRelations(candidates, cfg)

	maxRelations := cfg.MaxRelations
	if maxRelations <= 0 {
		maxRelations = 30
	}

	slices.SortFunc(candidates, func(a, b model.Relation) int {
		if a.Weight != b.Weight {
			return b.Weight - a.Weight
		}
		if a.FromID != b.FromID {
			return strings.Compare(a.FromID, b.FromID)
		}
		return strings.Compare(a.ToID, b.ToID)
	})

	if len(candidates) > maxRelations {
		candidates = candidates[:maxRelations]
	}

	result := make([]string, 0, len(candidates))
	for _, relation := range candidates {
		result = append(result, relation.ID)
	}

	slices.Sort(result)
	return result
}

func filterRelations(relations []model.Relation, cfg config.ComponentViewConfig) []model.Relation {
	result := make([]model.Relation, 0, len(relations))

	hiddenKinds := make(map[model.RelationKind]bool)
	for _, kind := range cfg.HideRelationKinds {
		hiddenKinds[model.RelationKind(kind)] = true
	}

	minWeight := cfg.MinRelationWeight
	if minWeight <= 0 {
		minWeight = 1
	}

	for _, relation := range relations {
		if hiddenKinds[relation.Kind] {
			continue
		}

		if relation.Kind != model.RelationEntrypoint && relation.Weight < minWeight {
			continue
		}

		result = append(result, relation)
	}

	return result
}

func relationIDsBetweenIncludedElements(relations []model.Relation, elementIDs []string) []string {
	included := make(map[string]bool, len(elementIDs))
	for _, id := range elementIDs {
		included[id] = true
	}

	result := make([]string, 0)
	for _, relation := range relations {
		if included[relation.FromID] && included[relation.ToID] {
			result = append(result, relation.ID)
		}
	}

	slices.Sort(result)
	return result
}

func makeViewKey(elementID string, prefix string) string {
	if prefix == "" {
		prefix = "focused"
	}

	return model.Sanitize(elementID + "_" + prefix)
}

func makeViewTitle(elementID string) string {
	return strings.ReplaceAll(elementID, "_", "/")
}
