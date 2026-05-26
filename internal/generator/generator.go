package generator

import (
	"github.com/DemidSergeev/gore/internal/config"
	"github.com/DemidSergeev/gore/internal/logger"
	"github.com/DemidSergeev/gore/internal/model"
	"github.com/DemidSergeev/gore/internal/viewbuilder"
)

// GenerateDSL является основной точкой входа конвейера генерации.
func GenerateDSL(m model.Model, views viewbuilder.ViewSet, cfg config.GeneratorConfig) (string, error) {
	logger.Log.Info("starting DSL generation")

	p := dslPrinter{}

	p.StartBlock("workspace")

	p.StartBlock("model")

	logger.Log.Debug("printing model hierarchy")
	printModelElements(&p, m.Systems)

	logger.Log.Debug("printing relations")
	printRelations(&p, m.Relations)

	p.EndBlock() // model

	logger.Log.Debug("printing views and styles")
	printViews(&p, views)

	p.EndBlock() // workspace

	logger.Log.Info("DSL generation completed")
	return p.String(), nil
}
