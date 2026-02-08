package model

// Model - общая модель
type Model struct {
	Components []Component
	Relations  []Relation
}

// Component описывает найденный Go-пакет
type Component struct {
	ID          string // Уникальный ID (путь к пакету)
	Name        string // Имя пакета
	Description string // Комментарий к пакету
}

// Relation описывает связь (импорт) между пакетами
type Relation struct {
	From        *Component // Исходный пакет
	To          *Component // Целевой пакет
	Description string     // Описание отношения
}
