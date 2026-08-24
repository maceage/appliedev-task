package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"slices"
	"strings"
)

// Types for sample_data/modules.json

type ModuleDefinition struct {
	Type         string   `json:"type"`
	Name         string   `json:"name"`
	Capabilities []string `json:"capabilities"`
	Description  string   `json:"description"`
}

// loadModules loads modules from the sample data file, keyed by module type
// for direct lookup. Types are unique, so a duplicate in the data is reported
// rather than silently overwriting an earlier entry.
func loadModules() (map[string]ModuleDefinition, error) {
	data, err := os.ReadFile("sample_data/modules.json")

	if err != nil {
		return nil, err
	}

	var modules []ModuleDefinition

	if err := json.Unmarshal(data, &modules); err != nil {
		return nil, err
	}

	modulesByType := make(map[string]ModuleDefinition, len(modules))

	for _, module := range modules {
		if module.Type == "" {
			return nil, fmt.Errorf("module %q has no type", module.Name)
		}

		if _, duplicate := modulesByType[module.Type]; duplicate {
			return nil, fmt.Errorf("duplicate module type %q", module.Type)
		}
		modulesByType[module.Type] = module
	}

	return modulesByType, nil
}

// handleListModules returns a handler for GET /modules over the modules
// loaded at startup.
func handleListModules(modules map[string]ModuleDefinition) http.HandlerFunc {
	// Flattened and sorted once here rather than per request: map iteration order
	// is randomised, and the endpoint stays a JSON array in a stable order.
	list := make([]ModuleDefinition, 0, len(modules))

	for _, module := range modules {
		list = append(list, module)
	}

	slices.SortFunc(list, func(a, b ModuleDefinition) int {
		return strings.Compare(a.Type, b.Type)
	})

	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(list); err != nil {
			log.Printf("failed to encode modules: %v", err)
		}
	}
}

// handleGetModule returns a handler for GET /modules/{moduleType} over the
// modules loaded at startup.
func handleGetModule(modules map[string]ModuleDefinition) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		module, found := modules[r.PathValue("moduleType")]

		if !found {
			http.Error(w, "Module not found", http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(module); err != nil {
			log.Printf("failed to encode module: %v", err)
		}
	}
}
