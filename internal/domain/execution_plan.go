// Package domain is intended to contain the custom types for the app for more flexibility
package domain

type ExecutionPlan struct {
	Batch  ExecutionBatch
	Layers []ExecutionLayer
}

type ExecutionBatch struct {
	BatchID         string
	BatchCode       string
	BatchRunID      string
	BatchParameters map[string]string
}

type ExecutionLayer struct {
	LayerID     string
	LayerCode   string
	LayerRunID  string
	LayerStatus string
	Modules     []ExecutionUnit
}

type ExecutionUnit struct {
	ModuleID           string
	ModuleCode         string
	ModuleRunID        string
	ModuleSourceSystem string
	ModuleStatus       string
}
