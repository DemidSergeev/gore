package parser

import (
	"github.com/DemidSergeev/gore/internal/config"
	"github.com/DemidSergeev/gore/internal/model"
)

// Parse analyzes the Go project at the specified directory and constructs a C4 model representation.
func Parse(dir string, cfg config.ParserConfig) model.Model {
	pkgs, mainModuleName := discoverPkgs(dir, cfg.Discover)
	analysisResult := analyzePkgs(pkgs)
	elements := resolveElements(analysisResult, mainModuleName, cfg.Resolver)
	model := buildModel(analysisResult, elements)
	model.Relations = buildRelations(model, analysisResult, elements)
	return model
}
