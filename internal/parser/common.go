package parser

type C4Level string

const (
	LevelSoftwareSystem C4Level = "Software System"
	LevelContainer      C4Level = "Container"
	LevelComponent      C4Level = "Component"
)

type Category string

const (
	CatDatabase      Category = "Database"
	CatMessageBroker Category = "Message broker"
	CatCache         Category = "Cache"
	CatExternalAPI   Category = "External API"
	CatCloudProvider Category = "Cloud Provider"
)

type DependencyMetadata struct {
	Name       string   `yaml:"name"`
	Technology string   `yaml:"technology"`
	Level      C4Level  `yaml:"c4level"`
	Category   Category `yaml:"category"`
}
