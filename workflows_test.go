package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeWorkflowsData creates sample_data/workflows.json under a fresh temp
// directory populated with raw and returns that directory's path.
func writeWorkflowsData(t *testing.T, raw string) string {
	t.Helper()

	dir := t.TempDir()

	if err := os.Mkdir(filepath.Join(dir, "sample_data"), 0o755); err != nil {
		t.Fatalf("failed to create sample_data dir: %v", err)
	}

	path := filepath.Join(dir, "sample_data", "workflows.json")

	if err := os.WriteFile(path, []byte(raw), 0o644); err != nil {
		t.Fatalf("failed to write %s: %v", path, err)
	}
	return dir
}

func TestLoadWorkflows(t *testing.T) {
	// Exercises the real sample_data/workflows.json shipped with the repo.
	workflows, err := loadWorkflows()

	if err != nil {
		t.Fatalf("loadWorkflows() returned error: %v", err)
	}

	if len(workflows) != 4 {
		t.Fatalf("len(workflows) = %d, want 4", len(workflows))
	}

	wf, found := workflows["workflow-perimeter-patrol"]

	if !found {
		t.Fatalf("expected workflow %q to be present", "workflow-perimeter-patrol")
	}

	if wf.Name != "Autonomous Perimeter Security Patrol" {
		t.Errorf("Name = %q, want %q", wf.Name, "Autonomous Perimeter Security Patrol")
	}

	if len(wf.Tasks) != 2 {
		t.Errorf("len(Tasks) = %d, want 2", len(wf.Tasks))
	}
}

func TestLoadWorkflows_MissingFile(t *testing.T) {
	chdir(t, t.TempDir())

	if _, err := loadWorkflows(); err == nil {
		t.Fatal("loadWorkflows() error = nil, want error for missing sample_data/workflows.json")
	}
}

func TestLoadWorkflows_MissingID(t *testing.T) {
	dir := writeWorkflowsData(t, `[{"name": "Nameless", "id": "", "tasks": []}]`)

	chdir(t, dir)

	_, err := loadWorkflows()

	if err == nil {
		t.Fatal("loadWorkflows() error = nil, want error for workflow with no id")
	}

	if !strings.Contains(err.Error(), "Nameless") {
		t.Errorf("error = %q, want it to mention the offending workflow name", err.Error())
	}
}

func TestLoadWorkflows_DuplicateID(t *testing.T) {
	dir := writeWorkflowsData(t, `[
		{"name": "First", "id": "dup", "tasks": []},
		{"name": "Second", "id": "dup", "tasks": []}
	]`)

	chdir(t, dir)

	_, err := loadWorkflows()

	if err == nil {
		t.Fatal("loadWorkflows() error = nil, want error for duplicate workflow id")
	}

	if !strings.Contains(err.Error(), "dup") {
		t.Errorf("error = %q, want it to mention the duplicate id", err.Error())
	}
}

func TestLoadWorkflows_InvalidJSON(t *testing.T) {
	dir := writeWorkflowsData(t, `not valid json`)

	chdir(t, dir)

	if _, err := loadWorkflows(); err == nil {
		t.Fatal("loadWorkflows() error = nil, want error for invalid JSON")
	}
}

func testWorkflows() map[string]Workflow {
	return map[string]Workflow{
		"workflow-b": {
			ID:   "workflow-b",
			Name: "Workflow B",
			Tasks: []Task{
				{Step: 1, Name: "Do a thing", Type: "drive"},
			},
		},
		"workflow-a": {
			ID:   "workflow-a",
			Name: "Workflow A",
		},
	}
}

func TestHandleGetWorkflow_Found(t *testing.T) {
	handler := handleGetWorkflow(testWorkflows())

	req := httptest.NewRequest(http.MethodGet, "/workflows/workflow-a", nil)
	req.SetPathValue("workflowId", "workflow-a")
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var got Workflow

	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	if got.ID != "workflow-a" || got.Name != "Workflow A" {
		t.Errorf("got = %+v, want workflow-a / Workflow A", got)
	}
}

func TestHandleGetWorkflow_NotFound(t *testing.T) {
	handler := handleGetWorkflow(testWorkflows())

	req := httptest.NewRequest(http.MethodGet, "/workflows/does-not-exist", nil)
	req.SetPathValue("workflowId", "does-not-exist")
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestHandleListWorkflows(t *testing.T) {
	handler := handleListWorkflows(testWorkflows())

	req := httptest.NewRequest(http.MethodGet, "/workflows", nil)
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want %q", ct, "application/json")
	}

	var got []Workflow

	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	if len(got) != 2 {
		t.Fatalf("len(got) = %d, want 2", len(got))
	}

	// Result must be sorted by ID regardless of map iteration order.
	if got[0].ID != "workflow-a" || got[1].ID != "workflow-b" {
		t.Errorf("got IDs [%q, %q], want [\"workflow-a\", \"workflow-b\"]", got[0].ID, got[1].ID)
	}
}

func TestHandleListWorkflows_Empty(t *testing.T) {
	handler := handleListWorkflows(map[string]Workflow{})

	req := httptest.NewRequest(http.MethodGet, "/workflows", nil)
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var got []Workflow

	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	if len(got) != 0 {
		t.Errorf("len(got) = %d, want 0", len(got))
	}
}
