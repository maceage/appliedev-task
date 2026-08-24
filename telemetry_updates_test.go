package main

import (
	"os"
	"path/filepath"
	"testing"
)

// writeTelemetryData creates sample_data/telemetry_updates.json under a fresh
// temp directory populated with raw and returns that directory's path.
func writeTelemetryData(t *testing.T, raw string) string {
	t.Helper()

	dir := t.TempDir()

	if err := os.Mkdir(filepath.Join(dir, "sample_data"), 0o755); err != nil {
		t.Fatalf("failed to create sample_data dir: %v", err)
	}

	path := filepath.Join(dir, "sample_data", "telemetry_updates.json")

	if err := os.WriteFile(path, []byte(raw), 0o644); err != nil {
		t.Fatalf("failed to write %s: %v", path, err)
	}
	return dir
}

func TestLoadTelemetryUpdates(t *testing.T) {
	// Exercises the real sample_data/telemetry_updates.json shipped with the repo.
	updates, err := loadTelemetryUpdates()

	if err != nil {
		t.Fatalf("loadTelemetryUpdates() returned error: %v", err)
	}

	if len(updates) != 155 {
		t.Fatalf("len(updates) = %d, want 155", len(updates))
	}

	for i := 1; i < len(updates); i++ {
		if updates[i].Timestamp.After(updates[i-1].Timestamp) {
			t.Fatalf("updates[%d].Timestamp = %v is after updates[%d].Timestamp = %v, want descending order",
				i, updates[i].Timestamp, i-1, updates[i-1].Timestamp)
		}
	}
}

func TestLoadTelemetryUpdates_SortedDescending(t *testing.T) {
	dir := writeTelemetryData(t, `[
		{"vehicle_id": "a", "timestamp": "2026-08-05T10:00:00Z", "position": {"lat": 0, "lng": 0}, "speed_kmh": 1, "battery_percent": 50},
		{"vehicle_id": "b", "timestamp": "2026-08-05T12:00:00Z", "position": {"lat": 0, "lng": 0}, "speed_kmh": 1, "battery_percent": 50},
		{"vehicle_id": "c", "timestamp": "2026-08-05T11:00:00Z", "position": {"lat": 0, "lng": 0}, "speed_kmh": 1, "battery_percent": 50}
	]`)
	chdir(t, dir)

	updates, err := loadTelemetryUpdates()

	if err != nil {
		t.Fatalf("loadTelemetryUpdates() returned error: %v", err)
	}

	if len(updates) != 3 {
		t.Fatalf("len(updates) = %d, want 3", len(updates))
	}

	gotOrder := []string{updates[0].VehicleID, updates[1].VehicleID, updates[2].VehicleID}
	wantOrder := []string{"b", "c", "a"}

	for i := range wantOrder {
		if gotOrder[i] != wantOrder[i] {
			t.Errorf("order = %v, want %v", gotOrder, wantOrder)
			break
		}
	}
}

func TestLoadTelemetryUpdates_MissingFile(t *testing.T) {
	chdir(t, t.TempDir())

	if _, err := loadTelemetryUpdates(); err == nil {
		t.Fatal("loadTelemetryUpdates() error = nil, want error for missing sample_data/telemetry_updates.json")
	}
}

func TestLoadTelemetryUpdates_InvalidJSON(t *testing.T) {
	dir := writeTelemetryData(t, `not valid json`)
	chdir(t, dir)

	if _, err := loadTelemetryUpdates(); err == nil {
		t.Fatal("loadTelemetryUpdates() error = nil, want error for invalid JSON")
	}
}
