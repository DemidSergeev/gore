package generator

import (
	"github.com/DemidSergeev/gore/internal/config"
	"github.com/DemidSergeev/gore/internal/model"
)

// GenerateDSL является основной точкой входа конвейера генерации
func GenerateDSL(m model.Model, cfg config.GeneratorConfig) (string, error) {
	p := dslPrinter{}

	p.StartBlock("workspace")

	p.StartBlock("model")
	// Этап 1: Элементы иерархии
	printModelElements(&p, m.Systems)
	// Этап 2: Плоский список связей
	printRelations(&p, m.Relations)
	p.EndBlock() // model

	// Этап 3: Представления и стили
	printViews(&p, m)

	p.EndBlock() // workspace

	return p.String(), nil
}
