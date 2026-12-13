package color

import (
	"math"
	"strconv"
)

// Steps are the names of the eleven colours in a scale, lightest first.
var Steps = []int{50, 100, 200, 300, 400, 500, 600, 700, 800, 900, 950}

// stepL is the OKLCH lightness of each step. 600 is the lightest step
// that still has 4.5:1 contrast with white as a grey, and 950 is dark
// enough to be the background in dark mode.
var stepL = []float64{0.975, 0.948, 0.895, 0.825, 0.74, 0.65, 0.555, 0.47, 0.385, 0.295, 0.21}

// stepChroma scales the seed's chroma along the scale. The ends are close
// to white and black and can't hold much colour anyway.
var stepChroma = []float64{0.12, 0.25, 0.45, 0.7, 0.9, 1, 1, 0.95, 0.85, 0.7, 0.55}

// Scale is a colour scale built from one colour.
type Scale struct {
	Hue    float64
	Chroma float64
	// Anchor is the index of the step that holds the seed colour exactly,
	// or -1 when the scale has no seed (neutral and status scales).
	Anchor int
	colors []RGB
}

// NewScale builds a scale around seed. The seed keeps its exact value in
// the step whose lightness is closest to it, and the steps next to it
// move a little towards it so the scale stays even.
func NewScale(seed RGB) Scale {
	o := seed.OKLCH()
	anchor := 0
	for i, l := range stepL {
		if math.Abs(l-o.L) < math.Abs(stepL[anchor]-o.L) {
			anchor = i
		}
	}
	d := o.L - stepL[anchor]
	s := Scale{Hue: o.H, Chroma: o.C, Anchor: anchor}
	for i := range Steps {
		if i == anchor {
			s.colors = append(s.colors, seed.Quantize())
			continue
		}
		pull := math.Max(0, 1-math.Abs(float64(i-anchor))/3)
		l := stepL[i] + d*pull
		s.colors = append(s.colors, OKLCH{l, o.C * stepChroma[i], o.H}.RGB().Quantize())
	}
	return s
}

// NewTintedScale builds a scale with a fixed hue and chroma and no seed.
// It's used for greys with a slight tint and for status colours.
func NewTintedScale(hue, chroma float64) Scale {
	s := Scale{Hue: hue, Chroma: chroma, Anchor: -1}
	for i := range Steps {
		s.colors = append(s.colors, OKLCH{stepL[i], chroma * stepChroma[i], hue}.RGB().Quantize())
	}
	return s
}

// Step returns a step by name, such as 600. It panics on a name that
// isn't in Steps, which is a bug in the caller.
func (s Scale) Step(n int) RGB {
	for i, v := range Steps {
		if v == n {
			return s.colors[i]
		}
	}
	panic("color: no step " + strconv.Itoa(n))
}

// Colors returns all the steps, lightest first.
func (s Scale) Colors() []RGB { return append([]RGB(nil), s.colors...) }

// At returns a colour of the scale's hue at any lightness. Surface colours
// that sit between steps, such as Material's surface containers, use it.
func (s Scale) At(l float64) RGB {
	// Chroma follows the same curve as the steps, read off by lightness.
	c := s.Chroma * stepChroma[0]
	for i := 1; i < len(stepL); i++ {
		if l >= stepL[i] {
			t := (l - stepL[i]) / (stepL[i-1] - stepL[i])
			c = s.Chroma * (stepChroma[i] + t*(stepChroma[i-1]-stepChroma[i]))
			break
		}
		c = s.Chroma * stepChroma[i]
	}
	return OKLCH{l, c, s.Hue}.RGB().Quantize()
}
