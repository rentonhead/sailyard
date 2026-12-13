package theme

import (
	"fmt"
	"math"

	"github.com/rentonhead/sailyard/internal/ui/color"
)

// Theme is everything the emitters need.
type Theme struct {
	Language Language
	Accent   color.RGB
	// Scales are the full colour scales, in a fixed order.
	Scales []NamedScale
	Light  Mode
	Dark   Mode
	Text   []TextStyle
	Space  []Size
	Radius []Size
	// ButtonRadius is the corner radius of buttons; -1 means pill-shaped.
	ButtonRadius float64
	// Control is the height of fields and medium buttons; small and
	// large buttons use ControlSmall and ControlLarge.
	Control      float64
	ControlSmall float64
	ControlLarge float64
	Motion       Motion
}

// NamedScale is a scale with its token name.
type NamedScale struct {
	Name  string
	Scale color.Scale
}

// Mode holds the colours for light or dark mode.
type Mode struct {
	Dark bool
	// Roles are the semantic colours that components use.
	Roles []Role
	// Material are the Material 3 colour scheme roles, named as in
	// Compose's ColorScheme, plus "shadow" for Flutter.
	Material []Role
}

// Role is a named colour. Alpha is 1 unless the role is see-through.
type Role struct {
	Name  string // camelCase, for code
	Path  string // dotted, for design tokens
	Color color.RGB
	Alpha float64
}

// Get returns a role by its code name.
func (m Mode) Get(name string) color.RGB {
	for _, r := range m.Roles {
		if r.Name == name {
			return r.Color
		}
	}
	for _, r := range m.Material {
		if r.Name == name {
			return r.Color
		}
	}
	panic("theme: no role " + name)
}

// TextStyle is one step of the type scale. Sizes are in points.
type TextStyle struct {
	Name       string
	Size       float64
	LineHeight float64
	Weight     int
	Tracking   float64
	Heading    bool // set in the heading font
	// Apple is the Dynamic Type style it scales with on iOS.
	Apple string
}

// Size is a named length in points.
type Size struct {
	Name  string
	Value float64
}

// Motion holds durations in milliseconds and the standard easing curve.
type Motion struct {
	Fast, Normal, Slow int
	Easing             [4]float64
}

// Build makes a theme. An empty accent uses the language's own.
func Build(lang Language, accent string) (Theme, error) {
	if accent == "" {
		accent = lang.Accent
	}
	seed, err := color.ParseHex(accent)
	if err != nil {
		return Theme{}, err
	}
	if seed.OKLCH().C < 0.02 {
		return Theme{}, fmt.Errorf("accent %s is almost grey; pick a colour with some saturation", accent)
	}
	a := color.NewScale(seed)
	o := seed.OKLCH()
	t := Theme{Language: lang, Accent: seed.Quantize()}
	t.Scales = []NamedScale{
		{"accent", a},
		{"neutral", color.NewTintedScale(lang.Neutral.Hue, lang.Neutral.Chroma)},
		{"secondary", color.NewTintedScale(o.H, math.Min(a.Chroma*0.3, 0.05))},
		{"tertiary", color.NewTintedScale(math.Mod(o.H+harmonies[lang.Harmony], 360), math.Min(a.Chroma*0.8, 0.14))},
		{"danger", color.NewTintedScale(harmonize(25, o.H, 18, 40), 0.19)},
		{"success", color.NewTintedScale(harmonize(150, o.H, 135, 165), 0.14)},
		{"warning", color.NewTintedScale(harmonize(65, o.H, 50, 85), 0.15)},
		{"info", color.NewTintedScale(harmonize(250, o.H, 225, 265), 0.13)},
	}
	t.Light = buildMode(t, false)
	t.Dark = buildMode(t, true)
	t.Text = typeScale(lang)
	t.Space = []Size{{"1", 4}, {"2", 8}, {"3", 12}, {"4", 16}, {"5", 20}, {"6", 24}, {"8", 32}, {"10", 40}, {"12", 48}, {"16", 64}}
	r := lang.Radius
	t.Radius = []Size{{"xs", r.XS}, {"sm", r.SM}, {"md", r.MD}, {"lg", r.LG}, {"xl", r.XL}}
	t.ButtonRadius = -1
	for _, s := range t.Radius {
		if s.Name == r.Button {
			t.ButtonRadius = s.Value
		}
	}
	t.Control = float64(lang.Density)
	t.ControlSmall = t.Control - 12
	t.ControlLarge = t.Control + 8
	t.Motion = Motion{Fast: 120, Normal: 220, Slow: 360, Easing: [4]float64{0.2, 0, 0, 1}}
	return t, nil
}

// Scale returns a scale by name.
func (t Theme) Scale(name string) color.Scale {
	for _, s := range t.Scales {
		if s.Name == name {
			return s.Scale
		}
	}
	panic("theme: no scale " + name)
}

var (
	white = color.RGB{R: 1, G: 1, B: 1}
	black = color.RGB{}
)

// harmonies are the hue turns, in degrees, from the accent to the
// tertiary colour. "tonal" is Material's own (+60).
var harmonies = map[string]float64{
	"tonal":         60,
	"analogous":     30,
	"complementary": 180,
	"split":         150,
	"triadic":       120,
}

// harmonize turns a status hue towards the accent by half the difference,
// at most 15 degrees, the way Material's Blend.harmonize does, so red,
// green, amber and blue sit with the brand instead of clashing with it.
// When the accent is already within 25 degrees, the status hue turns away
// instead, so a red brand's Save and Delete buttons don't look the same.
// The result stays inside [lo, hi] so danger still reads as red.
func harmonize(h, accent, lo, hi float64) float64 {
	d := math.Mod(accent-h+540, 360) - 180
	var out float64
	switch {
	case math.Abs(d) < 25 && d >= 0:
		out = accent - 25
	case math.Abs(d) < 25:
		out = accent + 25
	default:
		out = h + math.Copysign(math.Min(math.Abs(d)*0.5, 15), d)
	}
	return math.Max(lo, math.Min(hi, out))
}

// apartFrom looks for a step of s near step i that sits apart from the
// action colour and still works as a fill: it stands out from the page
// and carries a readable label. Darker steps are tried first, because a
// deeper red reads as more serious than a paler one. If none works, step
// i is kept.
func apartFrom(s color.Scale, i int, action, page color.RGB) color.RGB {
	cs := s.Colors()
	for d := 1; d < len(cs); d++ {
		for _, j := range []int{i + d, i - d} {
			if j < 0 || j >= len(cs) {
				continue
			}
			c := cs[j]
			if color.Distance(c, action) >= apart && color.Contrast(c, page) >= 3 &&
				color.Contrast(onColor(c, s.Step(950)), c) >= 4.5 {
				return c
			}
		}
	}
	return cs[i]
}

// apart is how far, in OKLab, a status fill must sit from the action
// colour; closer than this and the two buttons read as one.
const apart = 0.1

// onColor picks the text colour for a filled background: white or the
// dark end of the scale. The WCAG ratio alone prefers dark text on
// mid-tone colours such as orange or green, where most people read white
// more easily, so the background's lightness decides first: below an
// OKLab lightness of 0.65 (about where Material switches to light text)
// white is preferred whenever it reaches 4.5:1.
func onColor(bg color.RGB, dark color.RGB) color.RGB {
	w, d := color.Contrast(white, bg), color.Contrast(dark, bg)
	preferWhite := bg.OKLCH().L < 0.65
	switch {
	case preferWhite && w >= 4.5:
		return white
	case !preferWhite && d >= 4.5:
		return dark
	case w >= d:
		return white
	}
	return dark
}

// fill picks the step of a scale used as a filled background, such as a
// primary button. It starts at the preferred step and moves away from the
// page colour until the fill stands out from the page (3:1) and its label
// is readable (4.5:1).
func fill(s color.Scale, prefer int, page color.RGB, darkMode bool) (color.RGB, int) {
	i := indexOf(prefer)
	for {
		c := s.Colors()[i]
		if color.Contrast(c, page) >= 3 && color.Contrast(onColor(c, s.Step(950)), c) >= 4.5 {
			return c, i
		}
		if darkMode {
			if i == 0 {
				return c, i
			}
			i--
		} else {
			if i == len(color.Steps)-1 {
				return c, i
			}
			i++
		}
	}
}

func indexOf(step int) int {
	for i, s := range color.Steps {
		if s == step {
			return i
		}
	}
	panic("theme: no step")
}

func buildMode(t Theme, dark bool) Mode {
	a, n := t.Scale("accent"), t.Scale("neutral")
	if dark {
		// Saturated colours vibrate against dark backgrounds.
		a = a.Muted(0.85)
	}
	m := Mode{Dark: dark}
	add := func(name, path string, c color.RGB) {
		m.Roles = append(m.Roles, Role{Name: name, Path: path, Color: c, Alpha: 1})
	}
	var page, surface, muted color.RGB
	if dark {
		page, surface, muted = n.At(0.19), n.At(0.24), n.At(0.29)
	} else {
		page, surface, muted = white, white, n.Step(100)
		if t.Language.Background == "tinted" {
			page = n.Step(50)
		}
	}
	pick := func(light, darkStep int) int {
		if dark {
			return darkStep
		}
		return light
	}
	add("background", "surface.page", page)
	add("surface", "surface.default", surface)
	add("surfaceMuted", "surface.muted", muted)
	add("text", "text.default", n.Step(pick(950, 50)))
	add("textMuted", "text.muted", n.Step(pick(700, 300)))
	add("textInverse", "text.inverse", n.Step(pick(50, 950)))
	add("border", "border.default", map[bool]color.RGB{false: n.Step(200), true: n.At(0.36)}[dark])
	add("borderStrong", "border.strong", n.Step(pick(500, 600)))

	// The accent keeps its exact value as the action colour when it can.
	prefer := 600
	if a.Anchor >= 0 {
		prefer = color.Steps[a.Anchor]
	}
	if dark {
		prefer = 400
		if a.Anchor >= indexOf(300) && a.Anchor <= indexOf(500) {
			prefer = color.Steps[a.Anchor]
		}
	}
	action, ai := fill(a, prefer, page, dark)
	onAction := onColor(action, a.Step(950))
	// The pressed colour moves away from the text on it, so the label
	// gets clearer rather than fainter while a finger is down.
	pressed := ai - 1
	if onAction == white {
		pressed = ai + 1
	}
	pressed = max(0, min(pressed, len(color.Steps)-1))
	if color.Contrast(onAction, a.Colors()[pressed]) < color.Contrast(onAction, action) {
		pressed = ai
	}
	add("action", "action.default", action)
	add("actionPressed", "action.pressed", a.Colors()[pressed])
	add("onAction", "action.on", onAction)
	add("actionGradient", "action.gradient", gradientEnd(action, onAction, page))
	add("actionSubtle", "action.subtle", a.Step(pick(100, 900)))
	add("onActionSubtle", "action.onSubtle", a.Step(pick(800, 200)))
	add("link", "text.link", linkColor(a, page, dark))
	add("focus", "focus.ring", visible(a, pick(500, 400), page, dark))

	for _, s := range []string{"danger", "success", "warning", "info"} {
		sc := t.Scale(s)
		c, i := fill(sc, pick(600, 400), page, dark)
		if color.Distance(c, action) < apart {
			c = apartFrom(sc, i, action, page)
		}
		add(s, s+".default", c)
		add("on"+title(s), s+".on", onColor(c, sc.Step(950)))
		add(s+"Subtle", s+".subtle", sc.Step(pick(100, 900)))
		add("on"+title(s)+"Subtle", s+".onSubtle", sc.Step(pick(800, 200)))
	}
	m.Roles = append(m.Roles, Role{Name: "scrim", Path: "overlay.scrim", Color: black, Alpha: map[bool]float64{false: 0.4, true: 0.6}[dark]})
	// The coloured shadow under raised buttons.
	if dark {
		m.Roles = append(m.Roles, Role{Name: "actionShadow", Path: "action.shadow", Color: black, Alpha: 0.5})
	} else {
		m.Roles = append(m.Roles, Role{Name: "actionShadow", Path: "action.shadow", Color: action, Alpha: 0.35})
	}

	m.Material = material(t, m, dark)
	return m
}

// gradientEnd is the second stop of a gradient button: the action colour
// turned 25 degrees along the colour wheel (an analogous hue). Its
// lightness moves until the label is as readable as on the first stop
// and the stop still stands out from the page; when both can't hold, the
// gradient falls back to the plain action colour.
func gradientEnd(action, on, page color.RGB) color.RGB {
	o := action.OKLCH()
	end := color.OKLCH{L: o.L, C: o.C, H: math.Mod(o.H+25, 360)}
	step := -0.01
	if on != white {
		step = 0.01
	}
	for i := 0; i < 40; i++ {
		c := end.RGB().Quantize()
		if color.Contrast(on, c) >= 4.5 && color.Contrast(c, page) >= 3 {
			return c
		}
		end.L += step
	}
	return action
}

// linkColor is the accent as text on the page: the step closest to the
// action colour that is still readable as body text.
func linkColor(a color.Scale, page color.RGB, dark bool) color.RGB {
	steps := []int{600, 700, 800, 900}
	if dark {
		steps = []int{300, 200, 100}
	}
	for _, s := range steps {
		if color.Contrast(a.Step(s), page) >= 4.5 {
			return a.Step(s)
		}
	}
	return a.Step(steps[len(steps)-1])
}

// visible is the first step from prefer, moving away from the page, that
// stands out from it by 3:1. Focus rings use it.
func visible(s color.Scale, prefer int, page color.RGB, dark bool) color.RGB {
	i := indexOf(prefer)
	for i > 0 && i < len(color.Steps)-1 && color.Contrast(s.Colors()[i], page) < 3 {
		if dark {
			i--
		} else {
			i++
		}
	}
	return s.Colors()[i]
}

func title(s string) string { return string(s[0]-32) + s[1:] }

func material(t Theme, m Mode, dark bool) []Role {
	var out []Role
	set := func(name string, c color.RGB) { out = append(out, Role{Name: name, Color: c, Alpha: 1}) }
	get := m.Get
	pick := func(light, darkStep int) int {
		if dark {
			return darkStep
		}
		return light
	}
	n := t.Scale("neutral")
	set("primary", get("action"))
	set("onPrimary", get("onAction"))
	set("primaryContainer", get("actionSubtle"))
	set("onPrimaryContainer", get("onActionSubtle"))
	set("inversePrimary", t.Scale("accent").Step(pick(200, 600)))
	for _, name := range []string{"secondary", "tertiary"} {
		s := t.Scale(name)
		c, _ := fill(s, pick(600, 300), get("background"), dark)
		set(name, c)
		set("on"+title(name), onColor(c, s.Step(950)))
		set(name+"Container", s.Step(pick(100, 800)))
		set("on"+title(name)+"Container", s.Step(pick(900, 100)))
	}
	set("background", get("background"))
	set("onBackground", get("text"))
	set("surface", get("background"))
	set("onSurface", get("text"))
	set("surfaceVariant", get("surfaceMuted"))
	set("onSurfaceVariant", get("textMuted"))
	set("surfaceTint", get("action"))
	set("inverseSurface", n.Step(pick(900, 100)))
	set("inverseOnSurface", n.Step(pick(50, 900)))
	set("error", get("danger"))
	set("onError", get("onDanger"))
	set("errorContainer", get("dangerSubtle"))
	set("onErrorContainer", get("onDangerSubtle"))
	set("outline", get("borderStrong"))
	set("outlineVariant", get("border"))
	set("scrim", black)
	set("shadow", black)
	// Surface containers step from the page colour towards the text, the
	// way Material's tonal surfaces do.
	if dark {
		set("surfaceBright", n.At(0.33))
		set("surfaceContainer", n.At(0.25))
		set("surfaceContainerHigh", n.At(0.28))
		set("surfaceContainerHighest", n.At(0.31))
		set("surfaceContainerLow", n.At(0.22))
		set("surfaceContainerLowest", n.At(0.16))
		set("surfaceDim", get("background"))
	} else {
		set("surfaceBright", white)
		set("surfaceContainer", n.At(0.955))
		set("surfaceContainerHigh", n.At(0.94))
		set("surfaceContainerHighest", n.At(0.925))
		set("surfaceContainerLow", n.At(0.97))
		set("surfaceContainerLowest", white)
		set("surfaceDim", n.At(0.89))
	}
	// Fixed colours are the same in light and dark mode.
	for _, name := range []string{"primary", "secondary", "tertiary"} {
		scale := name
		if name == "primary" {
			scale = "accent"
		}
		s := t.Scale(scale)
		set(name+"Fixed", s.Step(100))
		set(name+"FixedDim", s.Step(200))
		set("on"+title(name)+"Fixed", s.Step(950))
		set("on"+title(name)+"FixedVariant", s.Step(700))
	}
	return out
}

// typeScale sizes the type from the language's body size. The steps
// follow Apple's text styles, so each one can scale with Dynamic Type.
func typeScale(l Language) []TextStyle {
	f := l.Type.BodySize / 17
	hw := l.Type.HeadingWeight
	base := []TextStyle{
		{"display", 34, 41, hw, l.Type.Tracking, true, "largeTitle"},
		{"title", 28, 34, hw, l.Type.Tracking, true, "title"},
		{"title2", 22, 28, hw, l.Type.Tracking / 2, true, "title2"},
		{"title3", 20, 25, min(hw, 600), 0, true, "title3"},
		{"headline", 17, 22, 600, 0, false, "headline"},
		{"body", 17, 22, 400, 0, false, "body"},
		{"callout", 16, 21, 400, 0, false, "callout"},
		{"subhead", 15, 20, 400, 0, false, "subheadline"},
		{"label", 15, 20, 500, 0, false, "subheadline"},
		{"footnote", 13, 18, 400, 0, false, "footnote"},
		{"caption", 12, 16, 400, 0, false, "caption"},
	}
	for i := range base {
		base[i].Size = math.Round(base[i].Size * f)
		base[i].LineHeight = math.Round(base[i].LineHeight * f)
	}
	return base
}

// Style returns a text style by name.
func (t Theme) Style(name string) TextStyle {
	for _, s := range t.Text {
		if s.Name == name {
			return s
		}
	}
	panic("theme: no text style " + name)
}

// MaterialType maps Material 3's 15 type roles onto the scale. Material
// has more large sizes than Apple's styles, so the display roles are
// scaled up from "display".
func (t Theme) MaterialType() []TextStyle {
	scaled := func(s TextStyle, k float64) TextStyle {
		s.Size = math.Round(s.Size * k)
		s.LineHeight = math.Round(s.LineHeight * k)
		return s
	}
	medium := func(s TextStyle) TextStyle { s.Weight = 500; return s }
	rename := func(name string, s TextStyle) TextStyle { s.Name = name; return s }
	return []TextStyle{
		rename("displayLarge", scaled(t.Style("display"), 1.6)),
		rename("displayMedium", scaled(t.Style("display"), 1.3)),
		rename("displaySmall", t.Style("display")),
		rename("headlineLarge", scaled(t.Style("title"), 1.15)),
		rename("headlineMedium", t.Style("title")),
		rename("headlineSmall", scaled(t.Style("title2"), 1.1)),
		rename("titleLarge", t.Style("title2")),
		rename("titleMedium", t.Style("headline")),
		rename("titleSmall", medium(t.Style("subhead"))),
		rename("bodyLarge", t.Style("body")),
		rename("bodyMedium", t.Style("subhead")),
		rename("bodySmall", t.Style("footnote")),
		rename("labelLarge", t.Style("label")),
		rename("labelMedium", medium(t.Style("caption"))),
		rename("labelSmall", medium(scaled(t.Style("caption"), 11.0/12))),
	}
}

// Role returns a named role with its alpha, from the semantic roles.
func (m Mode) Role(name string) Role {
	for _, r := range m.Roles {
		if r.Name == name {
			return r
		}
	}
	panic(fmt.Sprintf("theme: no role %q", name))
}

// HarmonyTurn is how many degrees the tertiary hue sits from the accent.
func (l Language) HarmonyTurn() float64 { return harmonies[l.Harmony] }
