// Package ui holds the UI kit's data: the design languages and the icon
// map. The code that turns them into theme files is in internal/ui.
package ui

import _ "embed"

// Languages is languages.yaml.
//
//go:embed languages.yaml
var Languages []byte

// Icons is icons.yaml.
//
//go:embed icons.yaml
var Icons []byte
