package model

import "strings"

// Element — общий интерфейс для всех сущностей (система, контейнер, компонент)
type Element struct {
	ID          string
	Name        string
	Description string
	Technology  string
	Tags        []string
}

type Model struct {
	Systems   []SoftwareSystem
	Relations []Relation
}

type SoftwareSystem struct {
	Element
	Containers []Container
	IsExternal bool
}

type Container struct {
	Element
	Components []Component
	IsExternal bool
}

type Component struct {
	Element
	Properties     map[string]string
	SourcePackages []string
}

type Relation struct {
	ID          string
	FromID      string
	ToID        string
	Kind        RelationKind
	Description string
	Technology  string
	Weight      int
	Evidence    []RelationEvidence
}

type RelationKind string

const (
	RelationEntrypoint RelationKind = "entrypoint"
	RelationInternal   RelationKind = "internal"
	RelationExternal   RelationKind = "external"
	RelationSupport    RelationKind = "support"
)

type RelationEvidence struct {
	FromPackage string
	ToPackage   string
	UsageKind   UsageKind
	Count       int
}

type UsageKind string

const (
	UsageImportOnly    UsageKind = "import"
	UsageFunctionCall  UsageKind = "function_call"
	UsageTypeReference UsageKind = "type_reference"
	UsageCompositeLit  UsageKind = "composite_literal"
)

func Sanitize(str string) string {
	r := strings.NewReplacer("/", "_", ".", "_", " ", "_")
	return r.Replace(str)
}
