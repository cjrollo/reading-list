// Package api holds the API's contract.
package api

import _ "embed"

// OpenAPI is the description that the API, the web app and the reference
// documentation all follow.
//
//go:embed openapi.yaml
var OpenAPI []byte
