// Package docs exposes the generated OpenAPI specification.
package docs

import _ "embed"

//go:embed swagger.json
var spec []byte

// Spec returns the generated Swagger 2.0 document.
func Spec() []byte {
	return spec
}
