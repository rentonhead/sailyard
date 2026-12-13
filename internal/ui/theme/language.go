// Package theme turns a design language and an accent colour into a
// complete theme: colour roles for light and dark mode, type, spacing,
// corners, depth and motion. The emitters in internal/ui/emit write it out
// for each framework.
package theme

import (
	"bytes"
	"fmt"
	"strings"
	"sync"

	"go.yaml.in/yaml/v3"

	"github.com/rentonhead/sailyard/internal/ui/color"
	"github.com/rentonhead/sailyard/ui"
)

// Language is one entry of ui/languages.yaml.
type Language struct {
	ID         string  `yaml:"id"`
	Name       string  `yaml:"name"`
	Summary    string  `yaml:"summary"`
	Accent     string  `yaml:"accent"`
	Neutral    Neutral `yaml:"neutral"`
	Background string  `yaml:"background"`
	Fonts      Fonts   `yaml:"fonts"`
	Type       Type    `yaml:"type"`
	Radius     Radius  `yaml:"radius"`
	Density    int     `yaml:"density"`
	Depth      string  `yaml:"depth"`
	Icons      string  `yaml:"icons"`
	Harmony    string  `yaml:"harmony"`
	Buttons    Buttons `yaml:"buttons"`
	Fields     string  `yaml:"fields"`
}

// Buttons is how a language draws its buttons.
type Buttons struct {
	// Primary is "solid", "gradient" (two analogous hues) or "raised"
	// (solid with a soft shadow in the accent colour).
	Primary string `yaml:"primary"`
	// Press is the feedback where the platform leaves it to the app:
	// "darken", "scale" or "fade". Android and Material keep their ripple.
	Press string `yaml:"press"`
	// Weight is the label's font weight.
	Weight int `yaml:"weight"`
}

type Neutral struct {
	Hue    float64 `yaml:"hue"`
	Chroma float64 `yaml:"chroma"`
}

type Fonts struct {
	Heading  string `yaml:"heading"`
	Body     string `yaml:"body"`
	Mono     string `yaml:"mono"`
	Fallback string `yaml:"fallback"`
}

type Type struct {
	HeadingWeight int     `yaml:"heading_weight"`
	BodySize      float64 `yaml:"body_size"`
	Tracking      float64 `yaml:"tracking"`
}

type Radius struct {
	XS     float64 `yaml:"xs"`
	SM     float64 `yaml:"sm"`
	MD     float64 `yaml:"md"`
	LG     float64 `yaml:"lg"`
	XL     float64 `yaml:"xl"`
	Button string  `yaml:"button"`
}

var (
	langOnce sync.Once
	langs    []Language
	langErr  error
)

// Languages returns every design language, in the order of the file.
func Languages() ([]Language, error) {
	langOnce.Do(func() {
		dec := yaml.NewDecoder(bytes.NewReader(ui.Languages))
		dec.KnownFields(true)
		if err := dec.Decode(&langs); err != nil {
			langErr = fmt.Errorf("ui/languages.yaml: %w", err)
			return
		}
		seen := map[string]bool{}
		for _, l := range langs {
			if err := l.validate(); err != nil {
				langErr = fmt.Errorf("ui/languages.yaml: %s: %w", l.ID, err)
				return
			}
			if seen[l.ID] {
				langErr = fmt.Errorf("ui/languages.yaml: %s is listed twice", l.ID)
				return
			}
			seen[l.ID] = true
		}
	})
	return langs, langErr
}

// Find returns the language with the given id.
func Find(id string) (Language, error) {
	all, err := Languages()
	if err != nil {
		return Language{}, err
	}
	for _, l := range all {
		if l.ID == id {
			return l, nil
		}
	}
	return Language{}, fmt.Errorf("there's no design language called %q; try one of: %s", id, strings.Join(IDs(), ", "))
}

// IDs lists the language ids.
func IDs() []string {
	all, _ := Languages()
	var ids []string
	for _, l := range all {
		ids = append(ids, l.ID)
	}
	return ids
}

func (l Language) validate() error {
	switch {
	case l.ID == "" || l.Name == "" || l.Summary == "":
		return fmt.Errorf("id, name and summary are required")
	case l.Background != "white" && l.Background != "tinted":
		return fmt.Errorf("background must be white or tinted")
	case l.Depth != "shadow" && l.Depth != "border" && l.Depth != "both":
		return fmt.Errorf("depth must be shadow, border or both")
	case l.Density != 44 && l.Density != 48 && l.Density != 52:
		return fmt.Errorf("density must be 44, 48 or 52")
	case l.Icons != "light" && l.Icons != "regular" && l.Icons != "bold":
		return fmt.Errorf("icons must be light, regular or bold")
	case l.Type.HeadingWeight < 100 || l.Type.HeadingWeight > 900 || l.Type.HeadingWeight%100 != 0:
		return fmt.Errorf("heading_weight must be a multiple of 100 from 100 to 900")
	case l.Type.BodySize < 14 || l.Type.BodySize > 18:
		return fmt.Errorf("body_size must be between 14 and 18")
	case l.Fonts.Heading == "" || l.Fonts.Body == "":
		return fmt.Errorf("fonts need a heading and a body font")
	}
	if _, ok := harmonies[l.Harmony]; !ok {
		return fmt.Errorf("harmony must be one of tonal, analogous, complementary, split or triadic")
	}
	switch {
	case l.Buttons.Primary != "solid" && l.Buttons.Primary != "gradient" && l.Buttons.Primary != "raised":
		return fmt.Errorf("buttons.primary must be solid, gradient or raised")
	case l.Buttons.Press != "darken" && l.Buttons.Press != "scale" && l.Buttons.Press != "fade":
		return fmt.Errorf("buttons.press must be darken, scale or fade")
	case l.Buttons.Weight < 400 || l.Buttons.Weight > 900 || l.Buttons.Weight%100 != 0:
		return fmt.Errorf("buttons.weight must be a multiple of 100 from 400 to 900")
	case l.Fields != "filled" && l.Fields != "outlined" && l.Fields != "underlined":
		return fmt.Errorf("fields must be filled, outlined or underlined")
	}
	switch l.Fonts.Fallback {
	case "default", "rounded", "serif", "mono":
	default:
		return fmt.Errorf("fonts.fallback must be default, rounded, serif or mono")
	}
	switch l.Radius.Button {
	case "xs", "sm", "md", "lg", "xl", "full":
	default:
		return fmt.Errorf("radius.button must be xs, sm, md, lg, xl or full")
	}
	r := l.Radius
	if !(r.XS <= r.SM && r.SM <= r.MD && r.MD <= r.LG && r.LG <= r.XL) {
		return fmt.Errorf("radii must grow from xs to xl")
	}
	if _, err := color.ParseHex(l.Accent); err != nil {
		return err
	}
	return nil
}
