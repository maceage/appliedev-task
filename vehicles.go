package main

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
