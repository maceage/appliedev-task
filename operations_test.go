package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// chdir switches the working directory for the duration of the test and
// restores it afterwards, so loadOperations's relative "sample_data/..."
// path can be pointed at fixtures without touching the real sample data.
func chdir(t *testing.T, dir string) {
	t.Helper()
	original, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("failed to chdir to %s: %v", dir, err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(original); err != nil {
			t.Fatalf("failed to restore working directory: %v", err)
		}
	})
}

// writeSampleData creates sample_data/operations.json under a fresh temp
// directory populated with raw and returns that directory's path.
func writeSampleData(t *testing.T, raw string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "sample_data"), 0o755); err != nil {
		t.Fatalf("failed to create sample_data dir: %v", err)
	}
	path := filepath.Join(dir, "sample_data", "operations.json")
	if err := os.WriteFile(path, []byte(raw), 0o644); err != nil {
		t.Fatalf("failed to write %s: %v", path, err)
	}
	return dir
}

func TestLoadOperations(t *testing.T) {
	// Exercises the real sample_data/operations.json shipped with the repo.
	operations, err := loadOperations()
	if err != nil {
		t.Fatalf("loadOperations() returned error: %v", err)
	}

	op, found := operations["operation-alpha"]
	if !found {
		t.Fatalf("expected operation %q to be present, got keys %v", "operation-alpha", keys(operations))
	}

	if op.Name != "Operation Alpha" {
		t.Errorf("Name = %q, want %q", op.Name, "Operation Alpha")
	}
	if op.Status != "active" {
		t.Errorf("Status = %q, want %q", op.Status, "active")
	}

	wantCreated := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if !op.CreatedAt.Equal(wantCreated) {
		t.Errorf("CreatedAt = %v, want %v", op.CreatedAt, wantCreated)
	}

	if len(op.VehiclesAllocated) != 6 {
		t.Fatalf("len(VehiclesAllocated) = %d, want 6", len(op.VehiclesAllocated))
	}
	wantFirstVehicle := VehicleAllocation{Vehicle: "V-01", Status: "active"}
	if op.VehiclesAllocated[0] != wantFirstVehicle {
		t.Errorf("VehiclesAllocated[0] = %+v, want %+v", op.VehiclesAllocated[0], wantFirstVehicle)
	}

	if len(op.OperatingZone) != 4 {
		t.Errorf("len(OperatingZone) = %d, want 4", len(op.OperatingZone))
	}
}

func TestLoadOperations_MissingFile(t *testing.T) {
	chdir(t, t.TempDir())

	if _, err := loadOperations(); err == nil {
		t.Fatal("loadOperations() error = nil, want error for missing sample_data/operations.json")
	}
}

func TestLoadOperations_MissingID(t *testing.T) {
	dir := writeSampleData(t, `[{"name": "Nameless", "id": "", "status": "active"}]`)
	chdir(t, dir)

	_, err := loadOperations()
	if err == nil {
		t.Fatal("loadOperations() error = nil, want error for operation with no id")
	}
	if !strings.Contains(err.Error(), "Nameless") {
		t.Errorf("error = %q, want it to mention the offending operation name", err.Error())
	}
}

func TestLoadOperations_DuplicateID(t *testing.T) {
	dir := writeSampleData(t, `[
		{"name": "First", "id": "dup", "status": "active"},
		{"name": "Second", "id": "dup", "status": "active"}
	]`)
	chdir(t, dir)

	_, err := loadOperations()
	if err == nil {
		t.Fatal("loadOperations() error = nil, want error for duplicate operation id")
	}
	if !strings.Contains(err.Error(), "dup") {
		t.Errorf("error = %q, want it to mention the duplicate id", err.Error())
	}
}

func TestLoadOperations_InvalidJSON(t *testing.T) {
	dir := writeSampleData(t, `not valid json`)
	chdir(t, dir)

	if _, err := loadOperations(); err == nil {
		t.Fatal("loadOperations() error = nil, want error for invalid JSON")
	}
}

func keys(m map[string]Operation) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	return ks
}

func testOperations() map[string]Operation {
	return map[string]Operation{
		"operation-b": {
			Name:   "Operation B",
			ID:     "operation-b",
			Status: "active",
			VehiclesAllocated: []VehicleAllocation{
				{Vehicle: "V-10", Status: "active"},
			},
		},
		"operation-a": {
			Name:   "Operation A",
			ID:     "operation-a",
			Status: "idle",
			VehiclesAllocated: []VehicleAllocation{
				{Vehicle: "V-01", Status: "idle"},
				{Vehicle: "V-02", Status: "active"},
			},
		},
	}
}

func TestHandleListOperations(t *testing.T) {
	handler := handleListOperations(testOperations())

	req := httptest.NewRequest(http.MethodGet, "/operations", nil)
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want %q", ct, "application/json")
	}

	var got []Operation
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	if len(got) != 2 {
		t.Fatalf("len(got) = %d, want 2", len(got))
	}
	// Result must be sorted by ID regardless of map iteration order.
	if got[0].ID != "operation-a" || got[1].ID != "operation-b" {
		t.Errorf("got IDs [%q, %q], want [\"operation-a\", \"operation-b\"]", got[0].ID, got[1].ID)
	}
}

func TestHandleListOperations_Empty(t *testing.T) {
	handler := handleListOperations(map[string]Operation{})

	req := httptest.NewRequest(http.MethodGet, "/operations", nil)
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var got []Operation
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("len(got) = %d, want 0", len(got))
	}
}

func TestHandleGetOperation_Found(t *testing.T) {
	handler := handleGetOperation(testOperations())

	req := httptest.NewRequest(http.MethodGet, "/operations/operation-a", nil)
	req.SetPathValue("operationId", "operation-a")
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var got Operation
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if got.ID != "operation-a" || got.Name != "Operation A" {
		t.Errorf("got = %+v, want operation-a / Operation A", got)
	}
}

func TestHandleGetOperation_NotFound(t *testing.T) {
	handler := handleGetOperation(testOperations())

	req := httptest.NewRequest(http.MethodGet, "/operations/does-not-exist", nil)
	req.SetPathValue("operationId", "does-not-exist")
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestHandleGetOperationVehicles_Found(t *testing.T) {
	handler := handleGetOperationVehicles(testOperations())

	req := httptest.NewRequest(http.MethodGet, "/operations/operation-a/vehicles", nil)
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var got []VehicleAllocation
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	want := testOperations()["operation-a"].VehiclesAllocated
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got = %+v, want %+v", got, want)
	}
}

func TestHandleGetOperationVehicles_NotFound(t *testing.T) {
	handler := handleGetOperationVehicles(testOperations())

	req := httptest.NewRequest(http.MethodGet, "/operations/does-not-exist/vehicles", nil)
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestHandleGetOperationVehicles_EmptyID(t *testing.T) {
	handler := handleGetOperationVehicles(testOperations())

	req := httptest.NewRequest(http.MethodGet, "/operations//vehicles", nil)
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}
