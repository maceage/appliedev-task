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

// Types for sample_data/workflows.json

type Workflow struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Tasks       []Task `json:"tasks"`
}

type Task struct {
	Step                 int            `json:"step"`
	Name                 string         `json:"name"`
	Type                 string         `json:"type"`
	RequiredCapabilities []string       `json:"required_capabilities"`
	Parameters           TaskParameters `json:"parameters"`
}

type TaskParameters struct {
	TargetZone    string       `json:"target_zone,omitempty"`
	Coordinates   *Coordinates `json:"coordinates,omitempty"`
	MinRange      int          `json:"min_range,omitempty"`
	Resolution    string       `json:"resolution,omitempty"`
	Prompt        string       `json:"prompt,omitempty"`
	VolumeLiters  int          `json:"volume_liters,omitempty"`
	WeightKG      int          `json:"weight_kg,omitempty"`
	SpeedLimitMPS float64      `json:"speed_limit_mps,omitempty"`
	InfraredMode  string       `json:"infrared_mode,omitempty"`
}

type Coordinates struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// loadWorkflows loads workflows from the sample data file, keyed by workflow
// ID for direct lookup. IDs are unique, so a duplicate in the data is reported
// rather than silently overwriting an earlier entry.
func loadWorkflows() (map[string]Workflow, error) {
	data, err := os.ReadFile("sample_data/workflows.json")

	if err != nil {
		return nil, err
	}

	var workflows []Workflow

	if err := json.Unmarshal(data, &workflows); err != nil {
		return nil, err
	}

	workflowsByID := make(map[string]Workflow, len(workflows))

	for _, workflow := range workflows {
		if workflow.ID == "" {
			return nil, fmt.Errorf("workflow %q has no id", workflow.Name)
		}

		if _, duplicate := workflowsByID[workflow.ID]; duplicate {
			return nil, fmt.Errorf("duplicate workflow id %q", workflow.ID)
		}
		workflowsByID[workflow.ID] = workflow
	}

	return workflowsByID, nil
}

// handleListWorkflows returns a handler for GET /workflows over the
// workflows loaded at startup.
func handleListWorkflows(workflows map[string]Workflow) http.HandlerFunc {
	// Flattened and sorted once here rather than per request: map iteration order
	// is randomised, and the endpoint stays a JSON array in a stable order.
	list := make([]Workflow, 0, len(workflows))

	for _, workflow := range workflows {
		list = append(list, workflow)
	}

	slices.SortFunc(list, func(a, b Workflow) int {
		return strings.Compare(a.ID, b.ID)
	})

	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(list); err != nil {
			log.Printf("failed to encode workflows: %v", err)
		}
	}
}

// handleGetWorkflow returns a handler for GET /workflows/{workflowId} over
// the workflows loaded at startup.
func handleGetWorkflow(workflows map[string]Workflow) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		workflow, found := workflows[r.PathValue("workflowId")]

		if !found {
			http.Error(w, "Workflow not found", http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(workflow); err != nil {
			log.Printf("failed to encode workflow: %v", err)
		}
	}
}
