package generator

import (
	"fmt"
	"sort"
	"strings"

	"github.com/DemidSergeev/gore/internal/model"
)

const maxPrintedProperties = 20

func printModelElements(p *dslPrinter, systems []model.SoftwareSystem) {
	for _, sys := range systems {
		if len(sys.Containers) == 0 {
			p.Line("%s = softwareSystem %q %q %q", sys.ID, sys.Name, sys.Description, sys.Technology)
			continue
		}

		p.StartBlock("%s = softwareSystem %q %q %q", sys.ID, sys.Name, sys.Description, sys.Technology)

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

	keys := make([]string, 0, len(comp.Properties))
	for k := range comp.Properties {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	printed := 0
	for _, k := range keys {
		if printed >= maxPrintedProperties {
			remaining := len(keys) - printed
			p.Line("%q %q", "Packages omitted", fmt.Sprintf("%d package descriptions omitted", remaining))
			break
		}

		p.Line("%q %q", k, comp.Properties[k])
		printed++
	}

	p.EndBlock()
	p.EndBlock()
}

func printRelations(p *dslPrinter, relations []model.Relation) {
	if len(relations) == 0 {
		return
	}

	p.Line("")

	for _, rel := range relations {
		p.Line("%s -> %s %q %q", rel.FromID, rel.ToID, rel.Description, rel.Technology)
	}
}
