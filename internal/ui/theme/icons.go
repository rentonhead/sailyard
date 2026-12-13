package theme

import (
	"bytes"
	"fmt"
	"sync"

	"go.yaml.in/yaml/v3"

	"github.com/rentonhead/sailyard/ui"
)

// Icon is one entry of the icon map: a meaning and the glyph name for it
// in each icon set.
type Icon struct {
	Name     string
	SF       string `yaml:"sf"`
	Material string `yaml:"material"`
	Flutter  string `yaml:"flutter"`
	Phosphor string `yaml:"phosphor"`
	Lucide   string `yaml:"lucide"`
}

var (
	iconOnce sync.Once
	icons    []Icon
	iconErr  error
)

// Icons returns the icon map in file order.
func Icons() ([]Icon, error) {
	iconOnce.Do(func() {
		var doc struct {
			Icons yaml.Node `yaml:"icons"`
		}
		dec := yaml.NewDecoder(bytes.NewReader(ui.Icons))
		dec.KnownFields(true)
		if iconErr = dec.Decode(&doc); iconErr != nil {
			return
		}
		n := doc.Icons
		for i := 0; i+1 < len(n.Content); i += 2 {
			var ic Icon
			if iconErr = n.Content[i+1].Decode(&ic); iconErr != nil {
				return
			}
			ic.Name = n.Content[i].Value
			if ic.SF == "" || ic.Material == "" || ic.Flutter == "" || ic.Phosphor == "" || ic.Lucide == "" {
				iconErr = fmt.Errorf("ui/icons.yaml: %s is missing a set", ic.Name)
				return
			}
			icons = append(icons, ic)
		}
	})
	return icons, iconErr
}
