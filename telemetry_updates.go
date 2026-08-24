package main

import (
	"encoding/json"
	"os"
	"slices"
	"time"
)

// Types for sample_data/telemetry_updates.json

type TelemetryUpdate struct {
	VehicleID      string    `json:"vehicle_id"`
	Timestamp      time.Time `json:"timestamp"`
	Position       Position  `json:"position"`
	SpeedKMH       float64   `json:"speed_kmh"`
	BatteryPercent int       `json:"battery_percent"`
}

// loadTelemetryUpdates loads telemetry updates from the sample data file.
// Unlike vehicles/operations/workflows/modules, updates aren't identified by
// a unique key - a vehicle can have many updates over time - so they're kept
// as a plain slice rather than a map, sorted newest-first by timestamp so
// consumers can find a vehicle's latest update without re-sorting.
func loadTelemetryUpdates() ([]TelemetryUpdate, error) {
	data, err := os.ReadFile("sample_data/telemetry_updates.json")

	if err != nil {
		return nil, err
	}

	var updates []TelemetryUpdate

	if err := json.Unmarshal(data, &updates); err != nil {
		return nil, err
	}

	slices.SortFunc(updates, func(a, b TelemetryUpdate) int {
		return b.Timestamp.Compare(a.Timestamp)
	})

	return updates, nil
}
