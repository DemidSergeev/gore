package generator

import "github.com/DemidSergeev/gore/internal/model"

// printViews генерирует стандартный набор диаграмм и стилей
func printViews(p *dslPrinter, m model.Model) {
	p.StartBlock("views")

	// Системный контекст (C1)
	p.StartBlock("systemContext main_system %q %q", "SystemContext", "System Context Diagram")
	p.Line("include *")
	p.Line("autoLayout")
	p.EndBlock()

	// Контейнеры (C2)
	p.StartBlock("container main_system %q %q", "Containers", "Containers Diagram")
	p.Line("include *")
	p.Line("autoLayout")
	p.EndBlock()

	// Компоненты (C3) - для основного приложения
	p.StartBlock("component api_app %q %q", "Components", "Component Diagram")
	p.Line("include *")
	// p.Line("autoLayout")
	p.EndBlock()

	// Блок стилей
	printStyles(p)

	p.Line("theme default")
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

	p.StartBlock("relationship %q", "Relationship")
	p.Line("routing Orthogonal")
	p.EndBlock()

	p.EndBlock()
}
