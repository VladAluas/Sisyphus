// Package domain is intended to contain the custom types for the app for more flexibility
package domain

import "net/url"

// ExecutionPlan carries configuration and run IDs together so workers can execute without reloading metadata.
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

// ExecutionUnit keeps the configured module ID for naming and the run ID for recording outcomes.
type ExecutionUnit struct {
	ModuleID           string
	ModuleCode         string
	ModuleRunID        string
	ModuleSourceSystem string
	ModuleStatus       string
	PostgreSQL         PostgreSQLSource
	SourcePath         string
	APIURL             string
	MinIOBucket        string
	TargetPath         string
}

type PostgreSQLSource struct {
	SecretPath string
	Query      string
}

// ObjectKey stays stable across retries. Escape the identifiers so a slash in a code stays within one key segment.
func (m ExecutionUnit) ObjectKey(extension string) string {
	return url.PathEscape(m.ModuleCode) + "_" + url.PathEscape(m.ModuleID) + extension
}
