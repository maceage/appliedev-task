package main

import "time"

// Types for sample_data/telemetry_updates.json

type TelemetryUpdate struct {
	VehicleID      string    `json:"vehicle_id"`
	Timestamp      time.Time `json:"timestamp"`
	Position       Position  `json:"position"`
	SpeedKMH       float64   `json:"speed_kmh"`
	BatteryPercent int       `json:"battery_percent"`
}
