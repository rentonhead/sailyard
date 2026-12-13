// Package color does the colour maths behind the UI kit: conversion between
// sRGB and OKLCH, fitting colours into the sRGB gamut, and WCAG contrast.
//
// Scales are built in OKLCH because its lightness follows what people see.
// Two colours with the same L look equally light whatever their hue, which
// isn't true of HSL.
package color

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// RGB is a colour in sRGB with components from 0 to 1.
type RGB struct{ R, G, B float64 }

// OKLCH is a colour in OKLCH: lightness 0 to 1, chroma from 0 (grey) to about
// 0.37, hue in degrees.
type OKLCH struct{ L, C, H float64 }

// ParseHex reads "#rrggbb" or "rrggbb".
func ParseHex(s string) (RGB, error) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) != 6 {
		return RGB{}, fmt.Errorf("colour %q should look like #2f6fe4", s)
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return RGB{}, fmt.Errorf("colour %q should look like #2f6fe4", s)
	}
	return RGB{float64(v>>16&0xff) / 255, float64(v>>8&0xff) / 255, float64(v&0xff) / 255}, nil
}

// MustHex is ParseHex for colours known to be valid.
func MustHex(s string) RGB {
	c, err := ParseHex(s)
	if err != nil {
		panic(err)
	}
	return c
}

// Hex returns the colour as "#rrggbb", clamped to the gamut.
func (c RGB) Hex() string {
	r, g, b := c.Bytes()
	return fmt.Sprintf("#%02x%02x%02x", r, g, b)
}

// Bytes returns the 8-bit components.
func (c RGB) Bytes() (uint8, uint8, uint8) {
	b := func(v float64) uint8 { return uint8(math.Round(clamp01(v) * 255)) }
	return b(c.R), b(c.G), b(c.B)
}

// Quantize rounds the colour to 8 bits per component, the precision it
// will have in code.
func (c RGB) Quantize() RGB {
	r, g, b := c.Bytes()
	return RGB{float64(r) / 255, float64(g) / 255, float64(b) / 255}
}

func clamp01(v float64) float64 { return math.Max(0, math.Min(1, v)) }

func toLinear(v float64) float64 {
	if v <= 0.04045 {
		return v / 12.92
	}
	return math.Pow((v+0.055)/1.055, 2.4)
}

func fromLinear(v float64) float64 {
	if v <= 0.0031308 {
		return v * 12.92
	}
	return 1.055*math.Pow(v, 1/2.4) - 0.055
}

// OKLCH converts sRGB to OKLCH, using Björn Ottosson's OKLab matrices.
func (c RGB) OKLCH() OKLCH {
	r, g, b := toLinear(c.R), toLinear(c.G), toLinear(c.B)
	l := math.Cbrt(0.4122214708*r + 0.5363325363*g + 0.0514459929*b)
	m := math.Cbrt(0.2119034982*r + 0.6806995451*g + 0.1073969566*b)
	s := math.Cbrt(0.0883024619*r + 0.2817188376*g + 0.6299787005*b)
	L := 0.2104542553*l + 0.7936177850*m - 0.0040720468*s
	A := 1.9779984951*l - 2.4285922050*m + 0.4505937099*s
	B := 0.0259040371*l + 0.7827717662*m - 0.8086757660*s
	h := math.Atan2(B, A) * 180 / math.Pi
	if h < 0 {
		h += 360
	}
	return OKLCH{L, math.Hypot(A, B), h}
}

// rgb converts to sRGB without fitting to the gamut.
func (c OKLCH) rgb() RGB {
	h := c.H * math.Pi / 180
	A, B := c.C*math.Cos(h), c.C*math.Sin(h)
	l := c.L + 0.3963377774*A + 0.2158037573*B
	m := c.L - 0.1055613458*A - 0.0638541728*B
	s := c.L - 0.0894841775*A - 1.2914855480*B
	l, m, s = l*l*l, m*m*m, s*s*s
	return RGB{
		fromLinear(4.0767416621*l - 3.3077115913*m + 0.2309699292*s),
		fromLinear(-1.2684380046*l + 2.6097574011*m - 0.3413193965*s),
		fromLinear(-0.0041960863*l - 0.7034186147*m + 1.7076147010*s),
	}
}

func inGamut(c RGB) bool {
	const eps = 1e-4
	return c.R >= -eps && c.R <= 1+eps && c.G >= -eps && c.G <= 1+eps && c.B >= -eps && c.B <= 1+eps
}

// RGB converts to sRGB. Colours outside the sRGB gamut keep their lightness
// and hue and lose chroma until they fit, which looks far better than
// clipping each channel.
func (c OKLCH) RGB() RGB {
	if c.L >= 1 {
		return RGB{1, 1, 1}
	}
	if c.L <= 0 {
		return RGB{}
	}
	if rgb := c.rgb(); inGamut(rgb) {
		return rgb
	}
	lo, hi := 0.0, c.C
	for i := 0; i < 30; i++ {
		mid := (lo + hi) / 2
		if inGamut(OKLCH{c.L, mid, c.H}.rgb()) {
			lo = mid
		} else {
			hi = mid
		}
	}
	rgb := OKLCH{c.L, lo, c.H}.rgb()
	return RGB{clamp01(rgb.R), clamp01(rgb.G), clamp01(rgb.B)}
}

// Luminance is the WCAG 2 relative luminance.
func (c RGB) Luminance() float64 {
	return 0.2126*toLinear(clamp01(c.R)) + 0.7152*toLinear(clamp01(c.G)) + 0.0722*toLinear(clamp01(c.B))
}

// Contrast is the WCAG 2 contrast ratio between two colours, from 1 to 21.
func Contrast(a, b RGB) float64 {
	la, lb := a.Quantize().Luminance(), b.Quantize().Luminance()
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// Distance is how different two colours look: the straight-line distance
// between them in OKLab. 0.02 is about the smallest difference people
// notice side by side; black and white are 1 apart.
func Distance(a, b RGB) float64 {
	x, y := a.OKLCH(), b.OKLCH()
	ax, ay := x.C*math.Cos(x.H*math.Pi/180), x.C*math.Sin(x.H*math.Pi/180)
	bx, by := y.C*math.Cos(y.H*math.Pi/180), y.C*math.Sin(y.H*math.Pi/180)
	return math.Sqrt((x.L-y.L)*(x.L-y.L) + (ax-bx)*(ax-bx) + (ay-by)*(ay-by))
}
