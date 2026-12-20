// Package httpapi serves api/openapi.yaml for api-gateway.
package httpapi

//go:generate go tool oapi-codegen -config oapi-codegen.yaml ../../../../../api/openapi.yaml
