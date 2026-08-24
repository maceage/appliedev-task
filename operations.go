package main

import "time"

// Types for sample_data/operations.json

type Operation struct {
	Name              string              `json:"name"`
	ID                string              `json:"id"`
	Status            string              `json:"status"`
	CreatedAt         time.Time           `json:"created_at"`
	UpdatedAt         time.Time           `json:"updated_at"`
	VehiclesAllocated []VehicleAllocation `json:"vehicles_allocated"`
	OperatingZone     []Position          `json:"operating_zone"`
}

type VehicleAllocation struct {
	Vehicle string `json:"vehicle"`
	Status  string `json:"status"`
}
