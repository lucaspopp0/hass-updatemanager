// Package openapi produces the OpenAPI document describing the server.
package openapi

import "encoding/json"

// Document returns the OpenAPI document as JSON.
//
// The server currently exposes no HTTP endpoints of its own, so the document
// has no paths yet. It exists so that spec and SDK generation have a valid
// input; add paths here as endpoints are introduced.
func Document() ([]byte, error) {
	return json.MarshalIndent(map[string]any{
		"openapi": "3.0.3",
		"info": map[string]any{
			"title":   "Update Manager",
			"version": "0.0.0",
		},
		"paths": map[string]any{},
	}, "", "  ")
}
