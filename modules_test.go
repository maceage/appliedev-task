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

// writeModulesData creates sample_data/modules.json under a fresh temp
// directory populated with raw and returns that directory's path.
func writeModulesData(t *testing.T, raw string) string {
	t.Helper()

	dir := t.TempDir()

	if err := os.Mkdir(filepath.Join(dir, "sample_data"), 0o755); err != nil {
		t.Fatalf("failed to create sample_data dir: %v", err)
	}

	path := filepath.Join(dir, "sample_data", "modules.json")

	if err := os.WriteFile(path, []byte(raw), 0o644); err != nil {
		t.Fatalf("failed to write %s: %v", path, err)
	}
	return dir
}

func TestLoadModules(t *testing.T) {
	// Exercises the real sample_data/modules.json shipped with the repo.
	modules, err := loadModules()

	if err != nil {
		t.Fatalf("loadModules() returned error: %v", err)
	}

	if len(modules) != 9 {
		t.Fatalf("len(modules) = %d, want 9", len(modules))
	}

	m, found := modules["tank"]

	if !found {
		t.Fatalf("expected module %q to be present", "tank")
	}

	if m.Name != "Fluid Tank" {
		t.Errorf("Name = %q, want %q", m.Name, "Fluid Tank")
	}

	if len(m.Capabilities) != 1 || m.Capabilities[0] != "liquid-storage" {
		t.Errorf("Capabilities = %v, want [\"liquid-storage\"]", m.Capabilities)
	}
}

func TestLoadModules_MissingFile(t *testing.T) {
	chdir(t, t.TempDir())

	if _, err := loadModules(); err == nil {
		t.Fatal("loadModules() error = nil, want error for missing sample_data/modules.json")
	}
}

func TestLoadModules_MissingType(t *testing.T) {
	dir := writeModulesData(t, `[{"name": "Nameless", "type": ""}]`)
	chdir(t, dir)

	_, err := loadModules()

	if err == nil {
		t.Fatal("loadModules() error = nil, want error for module with no type")
	}

	if !strings.Contains(err.Error(), "Nameless") {
		t.Errorf("error = %q, want it to mention the offending module name", err.Error())
	}
}

func TestLoadModules_DuplicateType(t *testing.T) {
	dir := writeModulesData(t, `[
		{"name": "First", "type": "dup"},
		{"name": "Second", "type": "dup"}
	]`)
	chdir(t, dir)

	_, err := loadModules()

	if err == nil {
		t.Fatal("loadModules() error = nil, want error for duplicate module type")
	}

	if !strings.Contains(err.Error(), "dup") {
		t.Errorf("error = %q, want it to mention the duplicate type", err.Error())
	}
}

func TestLoadModules_InvalidJSON(t *testing.T) {
	dir := writeModulesData(t, `not valid json`)

	chdir(t, dir)

	if _, err := loadModules(); err == nil {
		t.Fatal("loadModules() error = nil, want error for invalid JSON")
	}
}

func testModules() map[string]ModuleDefinition {
	return map[string]ModuleDefinition{
		"module-b": {
			Type:         "module-b",
			Name:         "Module B",
			Capabilities: []string{"cap-b"},
		},
		"module-a": {
			Type: "module-a",
			Name: "Module A",
		},
	}
}

func TestHandleGetModule_Found(t *testing.T) {
	handler := handleGetModule(testModules())

	req := httptest.NewRequest(http.MethodGet, "/modules/module-a", nil)
	req.SetPathValue("moduleType", "module-a")
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var got ModuleDefinition

	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	if got.Type != "module-a" || got.Name != "Module A" {
		t.Errorf("got = %+v, want module-a / Module A", got)
	}
}

func TestHandleGetModule_NotFound(t *testing.T) {
	handler := handleGetModule(testModules())

	req := httptest.NewRequest(http.MethodGet, "/modules/does-not-exist", nil)
	req.SetPathValue("moduleType", "does-not-exist")
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestHandleListModules(t *testing.T) {
	handler := handleListModules(testModules())

	req := httptest.NewRequest(http.MethodGet, "/modules", nil)
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want %q", ct, "application/json")
	}

	var got []ModuleDefinition

	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	if len(got) != 2 {
		t.Fatalf("len(got) = %d, want 2", len(got))
	}

	// Result must be sorted by type regardless of map iteration order.
	if got[0].Type != "module-a" || got[1].Type != "module-b" {
		t.Errorf("got types [%q, %q], want [\"module-a\", \"module-b\"]", got[0].Type, got[1].Type)
	}
}

func TestHandleListModules_Empty(t *testing.T) {
	handler := handleListModules(map[string]ModuleDefinition{})

	req := httptest.NewRequest(http.MethodGet, "/modules", nil)
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var got []ModuleDefinition

	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	if len(got) != 0 {
		t.Errorf("len(got) = %d, want 0", len(got))
	}
}
