package generator

import (
	"fmt"
	"sort"
	"strings"

	"github.com/DemidSergeev/gore/internal/config"
	"github.com/DemidSergeev/gore/internal/model"
)

// GenerateDSL translates the project model into Structurizr DSL.
func GenerateDSL(m model.Model, cfg config.GeneratorConfig) string {
	var sb strings.Builder

	writeLine(&sb, 0, `workspace {`)
	writeLine(&sb, 1, `model {`)

	for _, sys := range m.Systems {
		generateSystem(&sb, 2, sys)
	}

	if len(m.Relations) > 0 {
		sb.WriteString("\n")
		for _, rel := range m.Relations {
			generateRelation(&sb, 2, rel)
		}
	}

	writeLine(&sb, 1, `}`)

	generateViews(&sb, 1, m)

	writeLine(&sb, 0, `}`)

	return sb.String()
}

func writeLine(sb *strings.Builder, depth int, content string) {
	indent := strings.Repeat("  ", depth)
	sb.WriteString(indent)
	sb.WriteString(content)
	sb.WriteString("\n")
}

func generateSystem(sb *strings.Builder, depth int, sys model.SoftwareSystem) {
	if len(sys.Containers) == 0 {
		writeLine(sb, depth, fmt.Sprintf("%s = softwareSystem %q %q %q",
			sys.ID, sys.Name, sys.Description, sys.Technology))
		return
	}

	writeLine(sb, depth, fmt.Sprintf("%s = softwareSystem %q %q %q {",
		sys.ID, sys.Name, sys.Description, sys.Technology))

	for _, cont := range sys.Containers {
		generateContainer(sb, depth+1, cont)
	}

	writeLine(sb, depth, "}")
}

func generateContainer(sb *strings.Builder, depth int, cont model.Container) {
	tags := "Container"
	tags += "," + cont.Description
	if cont.IsExternal {
		tags += ",External"
	}

	if len(cont.Components) == 0 {
		writeLine(sb, depth, fmt.Sprintf("%s = container %q %q %q %q",
			cont.ID, cont.Name, cont.Description, cont.Technology, tags))
		return
	}

	writeLine(sb, depth, fmt.Sprintf("%s = container %q %q %q %q {",
		cont.ID, cont.Name, cont.Description, cont.Technology, tags))

	for _, comp := range cont.Components {
		generateComponent(sb, depth+1, comp)
	}

	writeLine(sb, depth, "}")
}

func generateComponent(sb *strings.Builder, depth int, c model.Component) {
	if len(c.Properties) == 0 {
		writeLine(sb, depth, fmt.Sprintf("%s = component %q %q %q",
			c.ID, c.Name, c.Description, c.Technology))
		return
	}

	writeLine(sb, depth, fmt.Sprintf("%s = component %q %q %q {",
		c.ID, c.Name, c.Description, c.Technology))

	writeLine(sb, depth+1, "properties {")

	// Sort keys for deterministic output
	keys := make([]string, 0, len(c.Properties))
	for k := range c.Properties {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		writeLine(sb, depth+2, fmt.Sprintf("%q %q", k, c.Properties[k]))
	}

	writeLine(sb, depth+1, "}")
	writeLine(sb, depth, "}")
}

func generateViews(sb *strings.Builder, depth int, m model.Model) {
	writeLine(sb, depth, `views {`)

	// Ищем основную систему и основной контейнер для построения вьюх
	// По нашей логике в Parse: main_system всегда первая, api_app внутри неё тоже.

	// Диаграмма контекста
	writeLine(sb, depth+1, `systemContext main_system "Context" "System Context Diagram" {`)
	writeLine(sb, depth+2, `include *`)
	writeLine(sb, depth+2, `autoLayout`)
	writeLine(sb, depth+1, `}`)

	// Диаграмма контейнеров
	writeLine(sb, depth+1, `container main_system "Containers" "Containers Diagram" {`)
	writeLine(sb, depth+2, `include *`)
	writeLine(sb, depth+2, `autoLayout`)
	writeLine(sb, depth+1, `}`)

	// Диаграмма компонентов
	writeLine(sb, depth+1, `component api_app "Components" "Component Diagram for API Application" {`)
	writeLine(sb, depth+2, `include *`)
	writeLine(sb, depth+2, `autoLayout`)
	writeLine(sb, depth+1, `}`)

	// Стилизация
	writeLine(sb, depth+1, `styles {`)
	writeLine(sb, depth+2, `element "External" {`)
	writeLine(sb, depth+3, `background #999999`)
	writeLine(sb, depth+3, `color #ffffff`)
	writeLine(sb, depth+2, `}`)
	writeLine(sb, depth+2, `element "Database" {`)
	writeLine(sb, depth+3, `shape Cylinder`)
	writeLine(sb, depth+2, `}`)
	writeLine(sb, depth+1, `}`)

	writeLine(sb, depth+1, `theme default`)
	writeLine(sb, depth, `}`)
}

func generateRelation(sb *strings.Builder, depth int, r model.Relation) {
	writeLine(sb, depth, fmt.Sprintf("%s -> %s %q %q", r.FromID, r.ToID, r.Description, "Code"))
}
