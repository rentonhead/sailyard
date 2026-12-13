package color

import (
	"math"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	for _, h := range []string{"#000000", "#ffffff", "#2f6fe4", "#cf432c", "#0e7c86", "#ffd60a", "#7f7f7f"} {
		c := MustHex(h)
		if got := c.OKLCH().RGB().Hex(); got != h {
			t.Errorf("%s came back as %s", h, got)
		}
	}
}

func TestContrast(t *testing.T) {
	cases := []struct {
		a, b string
		want float64
	}{
		{"#000000", "#ffffff", 21},
		{"#ffffff", "#ffffff", 1},
		{"#767676", "#ffffff", 4.54}, // the classic lightest grey that passes AA
	}
	for _, c := range cases {
		if got := Contrast(MustHex(c.a), MustHex(c.b)); math.Abs(got-c.want) > 0.01 {
			t.Errorf("Contrast(%s, %s) = %.3f, want %.2f", c.a, c.b, got, c.want)
		}
	}
}

func TestGamutMapping(t *testing.T) {
	// A chroma no sRGB colour has at this lightness: the result must be a
	// valid colour with the same lightness, not a clipped one.
	c := OKLCH{L: 0.7, C: 0.4, H: 150}.RGB()
	if !inGamut(c) {
		t.Fatalf("%v is outside sRGB", c)
	}
	if l := c.OKLCH().L; math.Abs(l-0.7) > 0.005 {
		t.Errorf("lightness moved to %.3f", l)
	}
}

func TestSeedKeptExactly(t *testing.T) {
	for _, h := range []string{"#2f6fe4", "#cf432c", "#ffd60a", "#1b1b3a"} {
		s := NewScale(MustHex(h))
		if got := s.Colors()[s.Anchor].Hex(); got != h {
			t.Errorf("seed %s became %s", h, got)
		}
	}
}

func TestParseHex(t *testing.T) {
	for _, bad := range []string{"", "#fff", "#gggggg", "12345678"} {
		if _, err := ParseHex(bad); err == nil {
			t.Errorf("ParseHex(%q) should fail", bad)
		}
	}
}

func TestHueDrift(t *testing.T) {
	// A yellow scale must turn towards orange as it darkens, not olive.
	s := NewScale(MustHex("#f5c518"))
	dark := s.Step(900).OKLCH().H
	if seed := MustHex("#f5c518").OKLCH().H; dark > seed-10 {
		t.Errorf("dark yellow hue %.1f should be well below the seed's %.1f", dark, seed)
	}
	// And a scale's ends stay close to its hue where drift is small.
	v := NewScale(MustHex("#7c3aed"))
	if d := math.Abs(v.Step(950).OKLCH().H - v.Hue); d > 5 {
		t.Errorf("violet drifted %.1f degrees", d)
	}
}
