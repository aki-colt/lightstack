//go:build windows || (darwin && !ios) || (linux && !android && (amd64 || arm64 || loong64))

package main

// Only register system-backed AAC decoders on supported desktop targets.
import _ "github.com/egoist/mygo/audio/aac"
