package supervisor

import _ "embed"

// OpenAPI is the backend-facing supervisor contract used to validate requests.
//
//go:embed openapi.yaml
var OpenAPI []byte
