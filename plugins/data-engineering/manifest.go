// Package deplugin exposes the embedded Data Engineering preview manifest.
package deplugin

import _ "embed"

//go:embed plugin.json
var manifest string

// Manifest returns the declarative preview catalog.
func Manifest() string {
	return manifest
}
