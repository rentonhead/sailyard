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

// stepChroma is how much of a hue's colour each step carries, relative
// to the most colourful step. The light and dark ends hold little colour;
// the curve follows the average of Tailwind's v4 palettes, measured in
// OKLCH (see docs/color.md).
var stepChroma = []float64{0.09, 0.21, 0.4, 0.65, 0.87, 0.97, 1, 0.88, 0.74, 0.6, 0.44}

// maxChroma caps chroma: beyond it colours look neon on screen.
const maxChroma = 0.26

// Hue drift. A colour that only gets lighter or darker at a fixed hue
// looks wrong at the ends: dark yellows turn olive, light blues turn
// lilac. Hand-tuned palettes rotate the hue along the scale instead:
// warm hues move towards red as they darken and towards yellow as they
// lighten, blues and cyans move towards violet as they darken. driftHue
// lists, every 30 degrees of OKLCH hue, how many degrees the lightest
// (50) and darkest (950) steps turn. It was fitted to Tailwind's v4
// palettes and smoothed.
var driftHue = [12][2]float64{
	{-6, 5},   // 0: pink
	{-5, 1},   // 30: red
	{24, -16}, // 60: orange, amber
	{18, -28}, // 90: yellow
	{-6, -2},  // 120: lime
	{4, 4},    // 150: green
	{-2, 10},  // 180: teal
	{-10, 13}, // 210: cyan
	{-3, 7},   // 240: sky
	{-5, 6},   // 270: blue, indigo
	{2, -2},   // 300: violet, purple
	{-4, 4},   // 330: fuchsia
}

// drift returns the hue turn, in degrees, at the lightest and darkest
// ends of a scale of hue h.
func drift(h float64) (light, dark float64) {
	h = math.Mod(h+360, 360)
	i := int(h / 30)
	t := (h - float64(i)*30) / 30
	a, b := driftHue[i%12], driftHue[(i+1)%12]
	return a[0] + t*(b[0]-a[0]), a[1] + t*(b[1]-a[1])
}

// hueAt is the hue of a step at lightness l, for a scale whose own hue
// sits at lightness l0.
func hueAt(h, l0, l float64) float64 {
	light, dark := drift(h)
	switch {
	case l > l0:
		return h + light*(l-l0)/(stepL[0]-l0)
	case l < l0:
		return h + dark*(l0-l)/(l0-stepL[len(stepL)-1])
	}
	return h
}

// Scale is a colour scale built from one colour.
type Scale struct {
	Hue    float64
	Chroma float64
	// Anchor is the index of the step that holds the seed colour exactly,
	// or -1 when the scale has no seed (neutral and status scales).
	Anchor int
	// baseL is the lightness the hue and chroma belong to.
	baseL  float64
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
	// Chroma is relative to the seed's step, so a pastel seed still gets
	// colourful middle steps.
	peak := math.Min(o.C/stepChroma[anchor], maxChroma)
	s := Scale{Hue: o.H, Chroma: peak, Anchor: anchor, baseL: o.L}
	for i := range Steps {
		if i == anchor {
			s.colors = append(s.colors, seed.Quantize())
			continue
		}
		pull := math.Max(0, 1-math.Abs(float64(i-anchor))/3)
		l := stepL[i] + d*pull
		s.colors = append(s.colors, OKLCH{l, peak * stepChroma[i], hueAt(o.H, o.L, l)}.RGB().Quantize())
	}
	return s
}

// NewTintedScale builds a scale with a fixed hue and chroma and no seed.
// It's used for greys with a slight tint and for status colours.
func NewTintedScale(hue, chroma float64) Scale {
	s := Scale{Hue: hue, Chroma: chroma, Anchor: -1, baseL: stepL[6]}
	for i := range Steps {
		s.colors = append(s.colors, OKLCH{stepL[i], chroma * stepChroma[i], hueAt(hue, s.baseL, stepL[i])}.RGB().Quantize())
	}
	return s
}

// Muted returns the scale with its chroma multiplied by k and no seed.
// Dark mode uses a muted accent: saturated colours vibrate against dark
// backgrounds.
func (s Scale) Muted(k float64) Scale {
	m := Scale{Hue: s.Hue, Chroma: s.Chroma * k, Anchor: -1, baseL: s.baseL}
	for i := range Steps {
		// Mute what the screen can show: a light blue is already held back
		// by the sRGB gamut, and muting the requested chroma alone would
		// leave it as bright as before.
		h := hueAt(s.Hue, s.baseL, stepL[i])
		shown := OKLCH{stepL[i], s.Chroma * stepChroma[i], h}.RGB().OKLCH().C
		m.colors = append(m.colors, OKLCH{stepL[i], shown * k, h}.RGB().Quantize())
	}
	return m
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
	return OKLCH{l, c, hueAt(s.Hue, s.baseL, l)}.RGB().Quantize()
}
