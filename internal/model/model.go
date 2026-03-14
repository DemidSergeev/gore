package model

// Element — общий интерфейс для всех сущностей (система, контейнер, компонент)
type Element struct {
	ID          string
	Name        string
	Description string
	Technology  string
}

type Model struct {
	Systems   []SoftwareSystem
	Relations []Relation
}

type SoftwareSystem struct {
	Element
	Containers []Container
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
