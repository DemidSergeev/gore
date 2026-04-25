package parser

import (
	"os"

	"gopkg.in/yaml.v3"
)

// Registry is now private; it's populated at startup
var registry = make(map[string]DependencyMetadata)

// LoadRegistry reads the YAML and populates the map
func LoadRegistry(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	var container struct {
		Dependencies map[string]DependencyMetadata `yaml:"dependencies"`
	}

	if err := yaml.Unmarshal(data, &container); err != nil {
		return err
	}

	registry = container.Dependencies
	return nil
}

func findDependency(pkgPath string) (DependencyMetadata, bool) {
	meta, ok := registry[pkgPath]
	return meta, ok
}
