package parser

type C4Level string

const (
	LevelSoftwareSystem C4Level = "Software System"
	LevelContainer      C4Level = "Container"
	LevelComponent      C4Level = "Component"
)

type DependencyMetadata struct {
	Name       string
	Technology string
	C4Level
	Category
}
