package generator

import (
	"sort"
	"strings"

	"github.com/DemidSergeev/gore/internal/model"
)

// printModelElements обходит системы и их внутренности
func printModelElements(p *dslPrinter, systems []model.SoftwareSystem) {
	for _, sys := range systems {
		tags := sys.Tags
		if sys.IsExternal {
			tags = append(tags, "External")
		}
		tagsStr := strings.Join(tags, ",")

		if len(sys.Containers) == 0 {
			p.Line("%s = softwareSystem %q %q %q", sys.ID, sys.Name, sys.Description, tagsStr)
			continue
		}

		p.StartBlock("%s = softwareSystem %q %q %q", sys.ID, sys.Name, sys.Description, tagsStr)
		for _, cont := range sys.Containers {
			printContainer(p, cont)
		}
		p.EndBlock()
	}
}

func printContainer(p *dslPrinter, cont model.Container) {
	tags := cont.Tags
	if cont.IsExternal {
		tags = append(tags, "External")
	}
	tagsStr := strings.Join(tags, ",")

	if len(cont.Components) == 0 {
		p.Line("%s = container %q %q %q %q", cont.ID, cont.Name, cont.Description, cont.Technology, tagsStr)
		return
	}

	p.StartBlock("%s = container %q %q %q %q", cont.ID, cont.Name, cont.Description, cont.Technology, tagsStr)
	for _, comp := range cont.Components {
		printComponent(p, comp)
	}
	p.EndBlock()
}

func printComponent(p *dslPrinter, comp model.Component) {
	if len(comp.Properties) == 0 {
		p.Line("%s = component %q %q %q", comp.ID, comp.Name, comp.Description, comp.Technology)
		return
	}

	p.StartBlock("%s = component %q %q %q", comp.ID, comp.Name, comp.Description, comp.Technology)

	p.StartBlock("properties")
	// Сортировка ключей для детерминизма
	keys := make([]string, 0, len(comp.Properties))
	for k := range comp.Properties {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	p.Line("\"Aggregated packages\" \"%d\"", len(comp.Properties))
	for _, k := range keys {
		p.Line("%q %q", k, comp.Properties[k])
	}

	p.EndBlock() // properties

	p.EndBlock() // component
}

func printRelations(p *dslPrinter, relations []model.Relation) {
	if len(relations) == 0 {
		return
	}
	p.Line("") // Пустая строка перед связями для красоты
	for _, rel := range relations {
		p.Line("%s -> %s %q %q %q", rel.FromID, rel.ToID, rel.Description, rel.Technology, "Relationship")
	}
}
