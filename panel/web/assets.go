package web

import _ "embed"

// IndexHTML is the embedded copy of the main control panel HTML for the mock server
// and fallback tooling. Production serves the configured on-disk template path.
//
//go:embed index.html
var IndexHTML []byte
