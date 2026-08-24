package main

import (
	"log"
	"net/http"
	"strings"
)

// Domain types now live alongside the sample data files they model:
// vehicles.go, modules.go, operations.go, workflows.go, telemetry_updates.go,
// and position.go (shared by operations and telemetry).

func main() {
	// Sample data is read once at startup; the handlers serve this snapshot.
	operations, err := loadOperations()

	if err != nil {
		log.Fatalf("Failed to load operations: %v", err)
	}

	log.Printf("Loaded %d operations", len(operations))

	vehicles, err := loadVehicles()

	if err != nil {
		log.Fatalf("Failed to load vehicles: %v", err)
	}

	log.Printf("Loaded %d vehicles", len(vehicles))

	workflows, err := loadWorkflows()

	if err != nil {
		log.Fatalf("Failed to load workflows: %v", err)
	}

	log.Printf("Loaded %d workflows", len(workflows))

	modules, err := loadModules()

	if err != nil {
		log.Fatalf("Failed to load modules: %v", err)
	}

	log.Printf("Loaded %d modules", len(modules))

	telemetryUpdates, err := loadTelemetryUpdates()

	if err != nil {
		log.Fatalf("Failed to load telemetry updates: %v", err)
	}
	
	log.Printf("Loaded %d telemetry updates", len(telemetryUpdates))

	listOperations := handleListOperations(operations)
	getOperation := handleGetOperation(operations)
	getOperationVehicles := handleGetOperationVehicles(operations)
	getAvailableVehicles := handleGetAvailableVehicles(operations, workflows, vehicles, modules)
	listVehicles := handleListVehicles(vehicles)
	getVehicle := handleGetVehicle(vehicles, telemetryUpdates)
	listWorkflows := handleListWorkflows(workflows)
	getWorkflow := handleGetWorkflow(workflows)
	listModules := handleListModules(modules)
	getModule := handleGetModule(modules)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /operations", listOperations)
	mux.HandleFunc("GET /vehicles", listVehicles)
	mux.HandleFunc("GET /vehicles/{vehicleId}", getVehicle)
	mux.HandleFunc("GET /workflows", listWorkflows)
	mux.HandleFunc("GET /workflows/{workflowId}", getWorkflow)
	mux.HandleFunc("GET /modules", listModules)
	mux.HandleFunc("GET /modules/{moduleType}", getModule)

	// Single-segment wildcard, so /operations/{operationId}/vehicles still falls
	// through to the subtree handler below.
	mux.HandleFunc("GET /operations/{operationId}", getOperation)

	// A fully literal-and-wildcard pattern, so ServeMux routes it ahead of the
	// single-segment {operationId} pattern above without needing the manual
	// suffix matching used for the /vehicles subtree below.
	mux.HandleFunc("GET /operations/{operationId}/workflows/{workflowId}/available-vehicles", getAvailableVehicles)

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
