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

func main() {
	// Sample data is read once at startup; the handlers serve this snapshot.
	operations, err := loadOperations()
	if err != nil {
		log.Fatalf("Failed to load operations: %v", err)
	}
	log.Printf("Loaded %d operations", len(operations))

	listOperations := handleListOperations(operations)
	getOperation := handleGetOperation(operations)
	getOperationVehicles := handleGetOperationVehicles(operations)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /operations", listOperations)

	// Single-segment wildcard, so /operations/{operationId}/vehicles still falls
	// through to the subtree handler below.
	mux.HandleFunc("GET /operations/{operationId}", getOperation)

	// Exact-match registration for /operations. Without it the mux's
	// trailing-slash rule redirects non-GET requests to the /operations/
	// subtree below, so they never reach a method check.
	mux.HandleFunc("/operations", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	})

	mux.HandleFunc("/operations/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/vehicles") {
			getOperationVehicles(w, r)
		} else {
			http.NotFound(w, r)
		}
	})

	port := ":8080"
	log.Printf("Server starting on %s", port)
	log.Fatal(http.ListenAndServe(port, redirectTrailingSlash(mux)))
}

// redirectTrailingSlash sends requests carrying a trailing slash to the
// canonical path, e.g. /operations/ redirects to /operations. 308 is used rather
// than 301 because it obliges clients to keep the method and body, so a
// redirected POST arrives as a POST. "/" is left untouched.
func redirectTrailingSlash(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(r.URL.Path) > 1 && strings.HasSuffix(r.URL.Path, "/") {
			target := *r.URL
			target.Path = strings.TrimRight(target.Path, "/")
			// RawPath is only set when it differs from the decoded path, and the
			// redirect is written from the escaped form, so it needs trimming too.
			if target.RawPath != "" {
				target.RawPath = strings.TrimRight(target.RawPath, "/")
			}

			// RequestURI keeps the query string and stays relative, so the
			// client's own scheme and host are preserved.
			http.Redirect(w, r, target.RequestURI(), http.StatusPermanentRedirect)
			return
		}

		next.ServeHTTP(w, r)
	})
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
