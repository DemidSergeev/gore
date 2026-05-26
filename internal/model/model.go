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
	Properties map[string]string
}

type Relation struct {
	FromID      string
	ToID        string
	Description string
	Technology  string
}

func Sanitize(str string) string {
	r := strings.NewReplacer("/", "_", ".", "_", " ", "_")
	return r.Replace(str)
}
