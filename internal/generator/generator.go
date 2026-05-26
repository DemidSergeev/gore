package generator

import (
	"github.com/DemidSergeev/gore/internal/config"
	"github.com/DemidSergeev/gore/internal/logger"
	"github.com/DemidSergeev/gore/internal/model"
)

// GenerateDSL является основной точкой входа конвейера генерации
func GenerateDSL(m model.Model, cfg config.GeneratorConfig) (string, error) {
	logger.Log.Info("starting DSL generation")
	p := dslPrinter{}

	p.StartBlock("workspace")

	p.StartBlock("model")
	// Этап 1: Элементы иерархии
	logger.Log.Debug("printing model hierarchy")
	printModelElements(&p, m.Systems)
	// Этап 2: Плоский список связей
	logger.Log.Debug("printing relations")
	printRelations(&p, m.Relations)
	p.EndBlock() // model

	// Этап 3: Представления и стили
	logger.Log.Debug("generating views and styles")
	printViews(&p, m)

	p.EndBlock() // workspace
	logger.Log.Info("DSL generation completed")

	return p.String(), nil
}
