package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// writeVehiclesData creates sample_data/vehicles.json under a fresh temp
// directory populated with raw and returns that directory's path.
func writeVehiclesData(t *testing.T, raw string) string {
	t.Helper()

	dir := t.TempDir()

	if err := os.Mkdir(filepath.Join(dir, "sample_data"), 0o755); err != nil {
		t.Fatalf("failed to create sample_data dir: %v", err)
	}

	path := filepath.Join(dir, "sample_data", "vehicles.json")

	if err := os.WriteFile(path, []byte(raw), 0o644); err != nil {
		t.Fatalf("failed to write %s: %v", path, err)
	}
	return dir
}

func TestLoadVehicles(t *testing.T) {
	// Exercises the real sample_data/vehicles.json shipped with the repo.
	vehicles, err := loadVehicles()

	if err != nil {
		t.Fatalf("loadVehicles() returned error: %v", err)
	}

	if len(vehicles) != 11 {
		t.Fatalf("len(vehicles) = %d, want 11", len(vehicles))
	}

	v, found := vehicles["7f2525e0-6d5f-46bd-9479-19061683503e"]

	if !found {
		t.Fatalf("expected vehicle %q to be present", "7f2525e0-6d5f-46bd-9479-19061683503e")
	}

	if v.Name != "V-01" {
		t.Errorf("Name = %q, want %q", v.Name, "V-01")
	}

	if v.Type != "blanc" {
		t.Errorf("Type = %q, want %q", v.Type, "blanc")
	}

	if len(v.Modules) != 3 {
		t.Errorf("len(Modules) = %d, want 3", len(v.Modules))
	}
}

func TestLoadVehicles_MissingFile(t *testing.T) {
	chdir(t, t.TempDir())

	if _, err := loadVehicles(); err == nil {
		t.Fatal("loadVehicles() error = nil, want error for missing sample_data/vehicles.json")
	}
}

func TestLoadVehicles_MissingID(t *testing.T) {
	dir := writeVehiclesData(t, `[{"name": "Nameless", "id": "", "type": "blanc", "modules": []}]`)
	chdir(t, dir)

	_, err := loadVehicles()

	if err == nil {
		t.Fatal("loadVehicles() error = nil, want error for vehicle with no id")
	}

	if !strings.Contains(err.Error(), "Nameless") {
		t.Errorf("error = %q, want it to mention the offending vehicle name", err.Error())
	}
}

func TestLoadVehicles_DuplicateID(t *testing.T) {
	dir := writeVehiclesData(t, `[
		{"name": "First", "id": "dup", "type": "blanc", "modules": []},
		{"name": "Second", "id": "dup", "type": "blanc", "modules": []}
	]`)

	chdir(t, dir)

	_, err := loadVehicles()

	if err == nil {
		t.Fatal("loadVehicles() error = nil, want error for duplicate vehicle id")
	}

	if !strings.Contains(err.Error(), "dup") {
		t.Errorf("error = %q, want it to mention the duplicate id", err.Error())
	}
}

func TestLoadVehicles_InvalidJSON(t *testing.T) {
	dir := writeVehiclesData(t, `not valid json`)

	chdir(t, dir)

	if _, err := loadVehicles(); err == nil {
		t.Fatal("loadVehicles() error = nil, want error for invalid JSON")
	}
}

func testVehicles() map[string]Vehicle {
	return map[string]Vehicle{
		"vehicle-b": {
			Name: "V-B",
			ID:   "vehicle-b",
			Type: "blanc",
			Modules: []VehicleModule{
				{Name: "Tank", Type: "tank", Capacity: 100},
			},
		},
		"vehicle-a": {
			Name: "V-A",
			ID:   "vehicle-a",
			Type: "3PT",
		},
	}
}

func TestHandleGetVehicle_Found(t *testing.T) {
	handler := handleGetVehicle(testVehicles(), nil)

	req := httptest.NewRequest(http.MethodGet, "/vehicles/vehicle-a", nil)
	req.SetPathValue("vehicleId", "vehicle-a")
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var got VehicleDetail

	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	if got.ID != "vehicle-a" || got.Name != "V-A" {
		t.Errorf("got = %+v, want vehicle-a / V-A", got)
	}
}

func TestHandleGetVehicle_NotFound(t *testing.T) {
	handler := handleGetVehicle(testVehicles(), nil)

	req := httptest.NewRequest(http.MethodGet, "/vehicles/does-not-exist", nil)
	req.SetPathValue("vehicleId", "does-not-exist")
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestHandleGetVehicle_LatestTelemetry(t *testing.T) {
	updates := []TelemetryUpdate{
		{VehicleID: "vehicle-a", Timestamp: time.Date(2026, 8, 5, 10, 0, 0, 0, time.UTC), BatteryPercent: 50},
		{VehicleID: "vehicle-a", Timestamp: time.Date(2026, 8, 5, 12, 0, 0, 0, time.UTC), BatteryPercent: 40},
		{VehicleID: "vehicle-a", Timestamp: time.Date(2026, 8, 5, 11, 0, 0, 0, time.UTC), BatteryPercent: 45},
		{VehicleID: "vehicle-b", Timestamp: time.Date(2026, 8, 5, 9, 0, 0, 0, time.UTC), BatteryPercent: 90},
	}
	handler := handleGetVehicle(testVehicles(), updates)

	req := httptest.NewRequest(http.MethodGet, "/vehicles/vehicle-a", nil)
	req.SetPathValue("vehicleId", "vehicle-a")
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var got VehicleDetail

	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	if got.LatestTelemetry == nil {
		t.Fatalf("LatestTelemetry = nil, want the 12:00 update")
	}

	if got.LatestTelemetry.BatteryPercent != 40 {
		t.Errorf("LatestTelemetry.BatteryPercent = %d, want 40 (the most recent update)", got.LatestTelemetry.BatteryPercent)
	}
}

func TestHandleGetVehicle_NoTelemetry(t *testing.T) {
	updates := []TelemetryUpdate{
		{VehicleID: "vehicle-b", Timestamp: time.Date(2026, 8, 5, 9, 0, 0, 0, time.UTC), BatteryPercent: 90},
	}
	handler := handleGetVehicle(testVehicles(), updates)

	req := httptest.NewRequest(http.MethodGet, "/vehicles/vehicle-a", nil)
	req.SetPathValue("vehicleId", "vehicle-a")
	rec := httptest.NewRecorder()
	handler(rec, req)

	var got VehicleDetail

	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	if got.LatestTelemetry != nil {
		t.Errorf("LatestTelemetry = %+v, want nil for a vehicle with no telemetry updates", got.LatestTelemetry)
	}
}

func TestHandleListVehicles(t *testing.T) {
	handler := handleListVehicles(testVehicles())

	req := httptest.NewRequest(http.MethodGet, "/vehicles", nil)
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want %q", ct, "application/json")
	}

	var got []Vehicle

	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	if len(got) != 2 {
		t.Fatalf("len(got) = %d, want 2", len(got))
	}

	// Result must be sorted by ID regardless of map iteration order.
	if got[0].ID != "vehicle-a" || got[1].ID != "vehicle-b" {
		t.Errorf("got IDs [%q, %q], want [\"vehicle-a\", \"vehicle-b\"]", got[0].ID, got[1].ID)
	}
}

func TestHandleListVehicles_Empty(t *testing.T) {
	handler := handleListVehicles(map[string]Vehicle{})

	req := httptest.NewRequest(http.MethodGet, "/vehicles", nil)
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var got []Vehicle

	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	if len(got) != 0 {
		t.Errorf("len(got) = %d, want 0", len(got))
	}
}
