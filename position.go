package main

// Position is shared: operating zone vertices in sample_data/operations.json and
// vehicle positions in sample_data/telemetry_updates.json.

type Position struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}
