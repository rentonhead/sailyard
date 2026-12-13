// Package rules holds the metadata of the store check rules: what each one
// checks, how serious it is, and the Apple or Google page it's based on.
// The logic lives in internal/check, keyed by rule id.
package rules

import "embed"

//go:embed *.yaml
var FS embed.FS
