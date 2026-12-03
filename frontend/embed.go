package frontend

import "embed"

// FS contains the compiled frontend assets for the Go server.
//
//go:embed dist
var FS embed.FS
