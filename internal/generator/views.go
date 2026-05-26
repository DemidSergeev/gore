package generator

import "github.com/DemidSergeev/gore/internal/viewbuilder"

// printViews генерирует секцию views на основе представлений,
// предварительно построенных модулем viewbuilder.
func printViews(p *dslPrinter, views viewbuilder.ViewSet) {
	p.StartBlock("views")

	for _, view := range views.Views {
		printView(p, view)
	}

	printStyles(p)

	p.Line("theme default")
	p.EndBlock()
}

func printView(p *dslPrinter, view viewbuilder.View) {
	switch view.Type {
	case viewbuilder.ViewSystemContext:
		p.StartBlock(
			"systemContext %s %q %q",
			view.ScopeID,
			view.Key,
			view.Description,
		)

	case viewbuilder.ViewContainer:
		p.StartBlock(
			"container %s %q %q",
			view.ScopeID,
			view.Key,
			view.Description,
		)

	case viewbuilder.ViewComponent:
		p.StartBlock(
			"component %s %q %q",
			view.ScopeID,
			view.Key,
			view.Description,
		)

	default:
		return
	}

	for _, elementID := range view.ElementIDs {
		p.Line("include %s", elementID)
	}

	if view.AutoLayout {
		p.Line("autoLayout")
	}

	p.EndBlock()
}

func printStyles(p *dslPrinter) {
	p.StartBlock("styles")

	p.StartBlock("element %q", "External")
	p.Line("background #999999")
	p.Line("color #ffffff")
	p.EndBlock()

	p.StartBlock("element %q", "Database")
	p.Line("shape Cylinder")
	p.EndBlock()

	p.EndBlock()
}
