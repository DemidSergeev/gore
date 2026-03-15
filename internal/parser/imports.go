package parser

import (
	"strings"

	"golang.org/x/tools/go/packages"
)

// getActiveImports анализирует файлы пакета и возвращает список путей импорта,
// которые используются активно (вызовы, инициализация).
func getActiveImports(pkg *packages.Package) map[string]bool {
	active := make(map[string]bool)

	for i, file := range pkg.Syntax {
		// Правило: Игнорируем тестовые файлы
		if strings.HasSuffix(pkg.GoFiles[i], "_test.go") {
			continue
		}

		// Для каждого импорта в этом файле проверяем активность
		for _, imp := range file.Imports {
			impPath := strings.Trim(imp.Path.Value, "\"")

			// Если это внутренняя зависимость нашего модуля — она всегда активна
			// (или мы можем применить тот же анализ, если хотим супер-чистую схему)

			// Если это внешняя зависимость из реестра — проверяем её
			if _, isExternal := findDependency(impPath); isExternal {
				if isActiveDependency(file, impPath) {
					active[impPath] = true
				}
			} else {
				// Для всех остальных (внутренних) считаем активными по умолчанию
				// (или добавьте вашу логику фильтрации)
				active[impPath] = true
			}
		}
	}
	return active
}
