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

// writeOperationsData creates sample_data/operations.json under a fresh temp
// directory populated with raw and returns that directory's path.
func writeOperationsData(t *testing.T, raw string) string {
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
	dir := writeOperationsData(t, `[{"name": "Nameless", "id": "", "status": "active"}]`)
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
	dir := writeOperationsData(t, `[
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
	dir := writeOperationsData(t, `not valid json`)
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

func testAvailableVehiclesWorkflows() map[string]Workflow {
	return map[string]Workflow{
		"workflow-irrigate": {
			ID:   "workflow-irrigate",
			Name: "Irrigate",
			Tasks: []Task{
				{
					Step:                 1,
					Name:                 "Irrigate",
					RequiredCapabilities: []string{"liquid-storage", "pump"},
				},
				{
					Step:                 2,
					Name:                 "Scan",
					RequiredCapabilities: []string{"thermal-scan"},
				},
			},
		},
		"workflow-no-tasks": {
			ID:   "workflow-no-tasks",
			Name: "No Tasks",
		},
	}
}

func testAvailableVehiclesModules() map[string]ModuleDefinition {
	return map[string]ModuleDefinition{
		"tank":   {Type: "tank", Name: "Fluid Tank", Capabilities: []string{"liquid-storage"}},
		"pump":   {Type: "pump", Name: "High-Pressure Pump", Capabilities: []string{"pump"}},
		"camera": {Type: "camera", Name: "Thermo Camera", Capabilities: []string{"thermal-scan"}},
		"light":  {Type: "light", Name: "LED Headlight Pack", Capabilities: []string{"illumination"}},
	}
}

func testAvailableVehiclesVehicles() map[string]Vehicle {
	return map[string]Vehicle{
		// Covers both tasks by combining three separate modules.
		"vehicle-full": {
			ID:   "vehicle-full",
			Name: "Full",
			Type: "truck",
			Modules: []VehicleModule{
				{Name: "Tank", Type: "tank"},
				{Name: "Pump", Type: "pump"},
				{Name: "Camera", Type: "camera"},
			},
		},
		// Covers task 1 (liquid-storage + pump) but not task 2: no match.
		"vehicle-combo": {
			ID:   "vehicle-combo",
			Name: "Combo",
			Type: "truck",
			Modules: []VehicleModule{
				{Name: "Tank", Type: "tank"},
				{Name: "Pump", Type: "pump"},
			},
		},
		// Covers task 2 (thermal-scan) but not task 1: no match.
		"vehicle-scanner": {
			ID:   "vehicle-scanner",
			Name: "Scanner",
			Type: "drone",
			Modules: []VehicleModule{
				{Name: "Camera", Type: "camera"},
			},
		},
		// Has a module, but its capability isn't required by any task.
		"vehicle-unrelated": {
			ID:   "vehicle-unrelated",
			Name: "Unrelated",
			Type: "drone",
			Modules: []VehicleModule{
				{Name: "Light", Type: "light"},
			},
		},
		// Only half of task 1's required capabilities: no match.
		"vehicle-partial": {
			ID:   "vehicle-partial",
			Name: "Partial",
			Type: "truck",
			Modules: []VehicleModule{
				{Name: "Tank", Type: "tank"},
			},
		},
		// No modules at all.
		"vehicle-empty": {
			ID:      "vehicle-empty",
			Name:    "Empty",
			Type:    "drone",
			Modules: []VehicleModule{},
		},
	}
}

func TestHandleGetAvailableVehicles_Found(t *testing.T) {
	handler := handleGetAvailableVehicles(testOperations(), testAvailableVehiclesWorkflows(), testAvailableVehiclesVehicles(), testAvailableVehiclesModules())

	req := httptest.NewRequest(http.MethodGet, "/operations/operation-a/workflows/workflow-irrigate/available-vehicles", nil)
	req.SetPathValue("operationId", "operation-a")
	req.SetPathValue("workflowId", "workflow-irrigate")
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

	// Only the vehicle covering every task's required capabilities qualifies;
	// vehicle-combo and vehicle-scanner each cover just one of the two tasks.
	if len(got) != 1 {
		t.Fatalf("len(got) = %d, want 1; got %+v", len(got), got)
	}

	if got[0].ID != "vehicle-full" {
		t.Errorf("got ID %q, want %q", got[0].ID, "vehicle-full")
	}
}

func TestHandleGetAvailableVehicles_NoTasks(t *testing.T) {
	handler := handleGetAvailableVehicles(testOperations(), testAvailableVehiclesWorkflows(), testAvailableVehiclesVehicles(), testAvailableVehiclesModules())

	req := httptest.NewRequest(http.MethodGet, "/operations/operation-a/workflows/workflow-no-tasks/available-vehicles", nil)
	req.SetPathValue("operationId", "operation-a")
	req.SetPathValue("workflowId", "workflow-no-tasks")
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var got []Vehicle

	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	// A workflow with no tasks has no capability requirements to fail, so
	// every vehicle vacuously covers "all tasks".
	if len(got) != len(testAvailableVehiclesVehicles()) {
		t.Errorf("len(got) = %d, want %d", len(got), len(testAvailableVehiclesVehicles()))
	}
}

func TestHandleGetAvailableVehicles_OperationNotFound(t *testing.T) {
	handler := handleGetAvailableVehicles(testOperations(), testAvailableVehiclesWorkflows(), testAvailableVehiclesVehicles(), testAvailableVehiclesModules())

	req := httptest.NewRequest(http.MethodGet, "/operations/does-not-exist/workflows/workflow-irrigate/available-vehicles", nil)
	req.SetPathValue("operationId", "does-not-exist")
	req.SetPathValue("workflowId", "workflow-irrigate")
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestHandleGetAvailableVehicles_WorkflowNotFound(t *testing.T) {
	handler := handleGetAvailableVehicles(testOperations(), testAvailableVehiclesWorkflows(), testAvailableVehiclesVehicles(), testAvailableVehiclesModules())

	req := httptest.NewRequest(http.MethodGet, "/operations/operation-a/workflows/does-not-exist/available-vehicles", nil)
	req.SetPathValue("operationId", "operation-a")
	req.SetPathValue("workflowId", "does-not-exist")
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestHandleGetAvailableVehicles_FilterByType_Matches(t *testing.T) {
	handler := handleGetAvailableVehicles(testOperations(), testAvailableVehiclesWorkflows(), testAvailableVehiclesVehicles(), testAvailableVehiclesModules())

	// vehicle-full is the only vehicle that both covers every task and is a
	// "truck", so it should still be the sole result with the filter applied.
	req := httptest.NewRequest(http.MethodGet, "/operations/operation-a/workflows/workflow-irrigate/available-vehicles?type=truck", nil)
	req.SetPathValue("operationId", "operation-a")
	req.SetPathValue("workflowId", "workflow-irrigate")
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var got []Vehicle

	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	if len(got) != 1 {
		t.Fatalf("len(got) = %d, want 1; got %+v", len(got), got)
	}

	if got[0].ID != "vehicle-full" {
		t.Errorf("got ID %q, want %q", got[0].ID, "vehicle-full")
	}
}

func TestHandleGetAvailableVehicles_FilterByType_ExcludesNonMatchingType(t *testing.T) {
	handler := handleGetAvailableVehicles(testOperations(), testAvailableVehiclesWorkflows(), testAvailableVehiclesVehicles(), testAvailableVehiclesModules())

	// vehicle-full is the only vehicle covering every task, but it's a
	// "truck", not a "drone", so no vehicle should match the filter.
	req := httptest.NewRequest(http.MethodGet, "/operations/operation-a/workflows/workflow-irrigate/available-vehicles?type=drone", nil)
	req.SetPathValue("operationId", "operation-a")
	req.SetPathValue("workflowId", "workflow-irrigate")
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
		t.Errorf("len(got) = %d, want 0; got %+v", len(got), got)
	}
}

func TestHandleGetAvailableVehicles_FilterByType_UnknownType(t *testing.T) {
	handler := handleGetAvailableVehicles(testOperations(), testAvailableVehiclesWorkflows(), testAvailableVehiclesVehicles(), testAvailableVehiclesModules())

	// No vehicle in the fixture has type "submarine", regardless of task
	// coverage, so the filter alone should produce an empty result.
	req := httptest.NewRequest(http.MethodGet, "/operations/operation-a/workflows/workflow-no-tasks/available-vehicles?type=submarine", nil)
	req.SetPathValue("operationId", "operation-a")
	req.SetPathValue("workflowId", "workflow-no-tasks")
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
		t.Errorf("len(got) = %d, want 0; got %+v", len(got), got)
	}
}

func TestHandleGetAvailableVehicles_FilterByType_NoTasksWorkflow(t *testing.T) {
	handler := handleGetAvailableVehicles(testOperations(), testAvailableVehiclesWorkflows(), testAvailableVehiclesVehicles(), testAvailableVehiclesModules())

	// With no tasks to fail capability coverage, the type filter alone
	// determines the result: every "truck" in the fixture qualifies.
	req := httptest.NewRequest(http.MethodGet, "/operations/operation-a/workflows/workflow-no-tasks/available-vehicles?type=truck", nil)
	req.SetPathValue("operationId", "operation-a")
	req.SetPathValue("workflowId", "workflow-no-tasks")
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var got []Vehicle

	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	wantIDs := []string{"vehicle-combo", "vehicle-full", "vehicle-partial"}

	if len(got) != len(wantIDs) {
		t.Fatalf("len(got) = %d, want %d; got %+v", len(got), len(wantIDs), got)
	}

	for i, want := range wantIDs {
		if got[i].ID != want {
			t.Errorf("got[%d].ID = %q, want %q", i, got[i].ID, want)
		}
	}
}

func TestHandleGetAvailableVehicles_NoTypeFilterReturnsAllTypes(t *testing.T) {
	handler := handleGetAvailableVehicles(testOperations(), testAvailableVehiclesWorkflows(), testAvailableVehiclesVehicles(), testAvailableVehiclesModules())

	// Omitting the "type" query parameter entirely should apply no type
	// filtering, matching the pre-existing behaviour.
	req := httptest.NewRequest(http.MethodGet, "/operations/operation-a/workflows/workflow-no-tasks/available-vehicles", nil)
	req.SetPathValue("operationId", "operation-a")
	req.SetPathValue("workflowId", "workflow-no-tasks")
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var got []Vehicle

	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	if len(got) != len(testAvailableVehiclesVehicles()) {
		t.Errorf("len(got) = %d, want %d", len(got), len(testAvailableVehiclesVehicles()))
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
