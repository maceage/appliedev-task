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

// Types for sample_data/vehicles.json

type Vehicle struct {
	Name          string          `json:"name"`
	ID            string          `json:"id"`
	Type          string          `json:"type"`
	Provider      string          `json:"provider,omitempty"`
	TelemetryOnly bool            `json:"telemetry_only,omitempty"`
	Modules       []VehicleModule `json:"modules"`
}

type VehicleModule struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Capacity    int    `json:"capacity,omitempty"`
	Range       int    `json:"range,omitempty"`
	MaxWeightKG int    `json:"max_weight_kg,omitempty"`
}

// loadVehicles loads vehicles from the sample data file, keyed by vehicle ID
// for direct lookup. IDs are unique, so a duplicate in the data is reported
// rather than silently overwriting an earlier entry.
func loadVehicles() (map[string]Vehicle, error) {
	data, err := os.ReadFile("sample_data/vehicles.json")

	if err != nil {
		return nil, err
	}

	var vehicles []Vehicle

	if err := json.Unmarshal(data, &vehicles); err != nil {
		return nil, err
	}

	vehiclesByID := make(map[string]Vehicle, len(vehicles))

	for _, vehicle := range vehicles {
		if vehicle.ID == "" {
			return nil, fmt.Errorf("vehicle %q has no id", vehicle.Name)
		}

		if _, duplicate := vehiclesByID[vehicle.ID]; duplicate {
			return nil, fmt.Errorf("duplicate vehicle id %q", vehicle.ID)
		}
		vehiclesByID[vehicle.ID] = vehicle
	}

	return vehiclesByID, nil
}

// VehicleDetail is the response shape for GET /vehicles/{vehicleId}: the
// vehicle plus its most recent telemetry update, if one exists.
type VehicleDetail struct {
	Vehicle
	LatestTelemetry *TelemetryUpdate `json:"latest_telemetry,omitempty"`
}

// handleGetVehicle returns a handler for GET /vehicles/{vehicleId} over the
// vehicles loaded at startup, enriching the response with each vehicle's
// latest telemetry update (by timestamp), if any were recorded.
func handleGetVehicle(vehicles map[string]Vehicle, telemetryUpdates []TelemetryUpdate) http.HandlerFunc {
	// Reduced to one latest update per vehicle ID once here rather than per
	// request, since the telemetry snapshot doesn't change after startup.
	latestByVehicleID := make(map[string]TelemetryUpdate, len(vehicles))

	for _, update := range telemetryUpdates {
		current, found := latestByVehicleID[update.VehicleID]

		if !found || update.Timestamp.After(current.Timestamp) {
			latestByVehicleID[update.VehicleID] = update
		}
	}

	return func(w http.ResponseWriter, r *http.Request) {
		vehicle, found := vehicles[r.PathValue("vehicleId")]

		if !found {
			http.Error(w, "Vehicle not found", http.StatusNotFound)
			return
		}

		detail := VehicleDetail{Vehicle: vehicle}

		if update, found := latestByVehicleID[vehicle.ID]; found {
			detail.LatestTelemetry = &update
		}

		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(detail); err != nil {
			log.Printf("failed to encode vehicle: %v", err)
		}
	}
}

// handleListVehicles returns a handler for GET /vehicles over the vehicles
// loaded at startup.
func handleListVehicles(vehicles map[string]Vehicle) http.HandlerFunc {
	// Flattened and sorted once here rather than per request: map iteration order
	// is randomised, and the endpoint stays a JSON array in a stable order.
	list := make([]Vehicle, 0, len(vehicles))

	for _, vehicle := range vehicles {
		list = append(list, vehicle)
	}

	slices.SortFunc(list, func(a, b Vehicle) int {
		return strings.Compare(a.ID, b.ID)
	})

	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(list); err != nil {
			log.Printf("failed to encode vehicles: %v", err)
		}
	}
}
