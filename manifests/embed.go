// Package manifests carries the course defaults inside the binary.
package manifests

import "embed"

//go:embed *.yaml chart
var Files embed.FS
