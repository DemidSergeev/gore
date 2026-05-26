package parser

import (
	"github.com/DemidSergeev/gore/internal/config"
	"github.com/DemidSergeev/gore/internal/logger"
	"github.com/DemidSergeev/gore/internal/model"
)

// Parse analyzes the Go project at the specified directory and constructs a C4 model representation.
func Parse(dir string, cfg config.ParserConfig) (model.Model, error) {
	logger.Log.Info("starting project parsing", "dir", dir)
	pkgs, err := discoverPkgs(dir, cfg.Discover)
	if err != nil {
		return model.Model{}, err
	}
	analysisResult := analyzePkgs(pkgs)
	resolveResult := resolveElements(analysisResult, cfg.Resolver)
	model := buildModel(resolveResult.Elements, cfg.Builder)
	model.Relations = buildRelations(analysisResult, resolveResult.PkgToID)
	logger.Log.Info("parsing completed")
	return model, nil
}
