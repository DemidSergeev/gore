package generator

import (
	"fmt"
	"strings"

	"github.com/DemidSergeev/gore/internal/model"
)

// Generate Structurizr DSL from project Model
func GenerateDSL(m model.Model) string {
	var sb strings.Builder

	writeLine(&sb, 0, `workspace {`)
	writeLine(&sb, 1, `model {`)
	writeLine(&sb, 2, `albumsApi = softwareSystem "Albums REST API" "Предоставляет REST API для управления музыкальными альбомами." {`)
	writeLine(&sb, 3, `apiApplication = container "API Application" "Основное приложение на Go, предоставляющее API." "Go" {`)

	// Компоненты
	for _, comp := range m.Components {
		writeLine(&sb, 4, generateComponent(comp))
	}

	writeLine(&sb, 3, `}`)
	writeLine(&sb, 2, `}`)

	// Отношения
	for _, rel := range m.Relations {
		writeLine(&sb, 2, generateRelation(rel))
	}

	writeLine(&sb, 1, `}`)

	writeLine(&sb, 1, `views {`)
	writeLine(&sb, 2, `component apiApplication "Components" "Диаграмма компонентов для API Application." {`)
	writeLine(&sb, 3, `include *`)
	writeLine(&sb, 3, `autoLayout`)
	writeLine(&sb, 3, `description "Отображает основные компоненты внутри API Application и их взаимодействие"`)
	writeLine(&sb, 2, `}`)

	writeLine(&sb, 2, `theme "default"`)
	writeLine(&sb, 1, `}`)
	writeLine(&sb, 0, `}`)

	return sb.String()
}

func writeLine(sb *strings.Builder, depth int, content string) {
	indent := strings.Repeat("  ", depth)
	sb.WriteString(indent)
	sb.WriteString(content)
	sb.WriteString("\n")
}

func generateComponent(c model.Component) string {
	return fmt.Sprintf("%s = component %q %q \"Go\" \"Component\"", sanitize(c.ID), c.Name, c.Description)
}

func generateRelation(r model.Relation) string {
	return fmt.Sprintf("%s -> %s %q %q", sanitize(r.From.ID), sanitize(r.To.ID), r.Description, "Technology")
}

func sanitize(str string) string {
	r := strings.NewReplacer("/", "_", ".", "_")
	return r.Replace(str)
}
