// Package web shares the browser's static brand mark with the native client.
package web

import _ "embed"

// Logo is the standalone LightStack mark.
//
//go:embed lightstack.svg
var Logo string
