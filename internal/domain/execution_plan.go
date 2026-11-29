// Package domain is intended to contain the custom types for the app for more flexibility
package domain

import "net/url"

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
	PostgreSQL         PostgreSQLSource
	CSVPath            string
	APIURL             string
	MinIOBucket        string
}

type PostgreSQLSource struct {
	SecretPath string
	Query      string
}

func (m ExecutionUnit) ObjectKey(extension string) string {
	return url.PathEscape(m.ModuleCode) + "_" + url.PathEscape(m.ModuleID) + extension
}
