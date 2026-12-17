// Package httpapi serves the content slice of api/openapi.yaml.
package httpapi

//go:generate go tool oapi-codegen -config oapi-codegen.yaml ../../../../../api/openapi.yaml
