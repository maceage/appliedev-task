package main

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
