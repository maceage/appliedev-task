package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"
)

// Types for sample_data/operations.json

type Operation struct {
	Name              string              `json:"name"`
	ID                string              `json:"id"`
	Status            string              `json:"status"`
	CreatedAt         time.Time           `json:"created_at"`
	UpdatedAt         time.Time           `json:"updated_at"`
	VehiclesAllocated []VehicleAllocation `json:"vehicles_allocated"`
	OperatingZone     []Position          `json:"operating_zone"`
}

type VehicleAllocation struct {
	Vehicle string `json:"vehicle"`
	Status  string `json:"status"`
}

// loadOperations loads operations from the sample data file, keyed by operation
// ID for direct lookup. IDs are unique, so a duplicate in the data is reported
// rather than silently overwriting an earlier entry.
func loadOperations() (map[string]Operation, error) {
	data, err := os.ReadFile("sample_data/operations.json")

	if err != nil {
		return nil, err
	}

	var operations []Operation

	if err := json.Unmarshal(data, &operations); err != nil {
		return nil, err
	}

	operationsByID := make(map[string]Operation, len(operations))

	for _, operation := range operations {
		if operation.ID == "" {
			return nil, fmt.Errorf("operation %q has no id", operation.Name)
		}

		if _, duplicate := operationsByID[operation.ID]; duplicate {
			return nil, fmt.Errorf("duplicate operation id %q", operation.ID)
		}
		operationsByID[operation.ID] = operation
	}

	return operationsByID, nil
}

// handleListOperations returns a handler for GET /operations over the
// operations loaded at startup.
func handleListOperations(operations map[string]Operation) http.HandlerFunc {
	// Flattened and sorted once here rather than per request: map iteration order
	// is randomised, and the endpoint stays a JSON array in a stable order.
	list := make([]Operation, 0, len(operations))

	for _, operation := range operations {
		list = append(list, operation)
	}
	slices.SortFunc(list, func(a, b Operation) int {
		return strings.Compare(a.ID, b.ID)
	})

	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(list); err != nil {
			log.Printf("failed to encode operations: %v", err)
		}
	}
}

// handleGetOperation returns a handler for GET /operations/{operationId} over
// the operations loaded at startup.
func handleGetOperation(operations map[string]Operation) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		operation, found := operations[r.PathValue("operationId")]

		if !found {
			http.Error(w, "Operation not found", http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(operation); err != nil {
			log.Printf("failed to encode operation: %v", err)
		}
	}
}

// handleGetAvailableVehicles returns a handler for
// GET /operations/{operationId}/workflows/{workflowId}/available-vehicles. A
// vehicle is available for the workflow if the combined capabilities of its
// installed modules (looked up by module type in modules.json) cover the
// required_capabilities of every one of the workflow's tasks. The optional
// "type" query parameter restricts results to vehicles of that type.
func handleGetAvailableVehicles(operations map[string]Operation, workflows map[string]Workflow, vehicles map[string]Vehicle, modules map[string]ModuleDefinition) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, found := operations[r.PathValue("operationId")]; !found {
			http.Error(w, "Operation not found", http.StatusNotFound)
			return
		}

		workflow, found := workflows[r.PathValue("workflowId")]

		if !found {
			http.Error(w, "Workflow not found", http.StatusNotFound)
			return
		}

		vehicleType := r.URL.Query().Get("type")
		available := make([]Vehicle, 0, len(vehicles))

		for _, vehicle := range vehicles {
			if vehicleType != "" && vehicle.Type != vehicleType {
				continue
			}

			if vehicleCoversAllTasks(vehicle, workflow.Tasks, modules) {
				available = append(available, vehicle)
			}
		}
		slices.SortFunc(available, func(a, b Vehicle) int {
			return strings.Compare(a.ID, b.ID)
		})

		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(available); err != nil {
			log.Printf("failed to encode available vehicles: %v", err)
		}
	}
}

// vehicleCoversAllTasks reports whether the combined capabilities of
// vehicle's installed modules satisfy every required capability of every
// task. Capabilities from all of a vehicle's modules are pooled together, so
// a task's requirements can be met by a combination of modules rather than
// needing a single module that covers them all.
func vehicleCoversAllTasks(vehicle Vehicle, tasks []Task, modules map[string]ModuleDefinition) bool {
	capabilities := make(map[string]bool)

	for _, module := range vehicle.Modules {
		if def, found := modules[module.Type]; found {
			for _, capability := range def.Capabilities {
				capabilities[capability] = true
			}
		}
	}

	for _, task := range tasks {
		for _, capability := range task.RequiredCapabilities {
			if !capabilities[capability] {
				return false
			}
		}
	}

	return true
}

// handleGetOperationVehicles returns a handler for
// GET /operations/{operationId}/vehicles over the operations loaded at startup.
func handleGetOperationVehicles(operations map[string]Operation) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Extract operation ID from URL path
		path := strings.TrimPrefix(r.URL.Path, "/operations/")
		operationID := strings.TrimSuffix(path, "/vehicles")

		if operationID == "" {
			http.Error(w, "Operation ID is required", http.StatusBadRequest)
			return
		}

		operation, found := operations[operationID]

		if !found {
			http.Error(w, "Operation not found", http.StatusNotFound)
			return
		}

		// Return the vehicles allocated
		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(operation.VehiclesAllocated); err != nil {
			log.Printf("failed to encode vehicle allocations: %v", err)
		}
	}
}
