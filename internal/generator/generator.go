package generator

import "github.com/DemidSergeev/gore/internal/model"

// Generate Structurizr DSL from project Model
func GenerateDSL(model model.Model) string {
	return `
	workspace "Test" "Description" {
		model {
			system = softwareSystem "System" "Description"
		}

		views {
			systemContext system "SystemContextTitle" "Description" {
				include *
				autoLayout
				description "Detailed description"
			}
		}
	}`
}
