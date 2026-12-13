package theme

import (
	"fmt"
	"math"
	"math/rand"
	"testing"

	"github.com/rentonhead/sailyard/internal/ui/color"
)

// pairs are the colour pairs that have to be readable: text on the
// backgrounds it sits on (4.5:1), and controls against the page (3:1).
var pairs = []struct {
	fg, bg string
	min    float64
}{
	{"text", "background", 7},
	{"text", "surface", 7},
	{"text", "surfaceMuted", 4.5},
	{"textMuted", "background", 4.5},
	{"textMuted", "surface", 4.5},
	{"textMuted", "surfaceMuted", 4.5},
	{"onAction", "action", 4.5},
	{"onAction", "actionPressed", 4.5},
	{"onActionSubtle", "actionSubtle", 4.5},
	{"link", "background", 4.5},
	{"link", "surface", 4.5},
	{"action", "background", 3},
	{"actionGradient", "background", 3},
	{"borderStrong", "background", 3},
	{"borderStrong", "surface", 3},
	{"focus", "background", 3},
	{"onDanger", "danger", 4.5},
	{"onDangerSubtle", "dangerSubtle", 4.5},
	{"onDangerSubtle", "background", 4.5},
	{"onSuccess", "success", 4.5},
	{"onSuccessSubtle", "successSubtle", 4.5},
	{"onWarning", "warning", 4.5},
	{"onWarningSubtle", "warningSubtle", 4.5},
	{"onInfo", "info", 4.5},
	{"onInfoSubtle", "infoSubtle", 4.5},
	{"danger", "background", 3},
	{"textInverse", "inverseSurface", 4.5},
	{"onPrimaryContainer", "primaryContainer", 4.5},
	{"onSecondary", "secondary", 4.5},
	{"onSecondaryContainer", "secondaryContainer", 4.5},
	{"onTertiary", "tertiary", 4.5},
	{"onTertiaryContainer", "tertiaryContainer", 4.5},
	{"inverseOnSurface", "inverseSurface", 4.5},
	{"onSurface", "surfaceContainerHighest", 4.5},
	{"onSurfaceVariant", "surfaceContainerHighest", 4.5},
	{"onPrimaryFixed", "primaryFixed", 4.5},
	{"onPrimaryFixedVariant", "primaryFixed", 4.5},
	{"onAction", "actionGradient", 4.5},
}

func checkContrast(t *testing.T, th Theme, label string) {
	t.Helper()
	for _, m := range []Mode{th.Light, th.Dark} {
		mode := map[bool]string{false: "light", true: "dark"}[m.Dark]
		for _, p := range pairs {
			got := color.Contrast(m.Get(p.fg), m.Get(p.bg))
			if got < p.min {
				t.Errorf("%s %s: %s %s on %s %s is %.2f:1, want %.1f:1",
					label, mode, p.fg, m.Get(p.fg).Hex(), p.bg, m.Get(p.bg).Hex(), got, p.min)
			}

		}
	}
}

func TestLanguagesAreReadable(t *testing.T) {
	all, err := Languages()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) < 3 {
		t.Fatalf("only %d languages", len(all))
	}
	for _, l := range all {
		th, err := Build(l, "")
		if err != nil {
			t.Fatal(err)
		}
		checkContrast(t, th, l.ID)
		// The language's own accent should be the action colour as it is,
		// in light mode at least.
		if got := th.Light.Get("action").Hex(); got != th.Accent.Hex() {
			t.Errorf("%s: light action is %s, want the accent %s", l.ID, got, th.Accent.Hex())
		}
	}
}

// Whatever accent an app picks, the theme has to stay readable.
func TestAnyAccentIsReadable(t *testing.T) {
	accents := []string{"#ffd60a", "#00ff00", "#ff0000", "#0000ff", "#00ffff", "#ff00ff", "#1b1b3a", "#f5c2c7", "#7a5c00", "#ff9500"}
	r := rand.New(rand.NewSource(1))
	for len(accents) < 300 {
		accents = append(accents, fmt.Sprintf("#%06x", r.Intn(1<<24)))
	}
	// Every language: tinted pages and harmonies differ between them.
	for _, id := range IDs() {
		l, _ := Find(id)
		for _, a := range accents {
			th, err := Build(l, a)
			if err != nil {
				continue // almost grey; Build says so
			}
			checkContrast(t, th, id+" "+a)
			for _, m := range []Mode{th.Light, th.Dark} {
				for _, s := range []string{"danger", "success", "warning", "info"} {
					if d := color.Distance(m.Get(s), m.Get("action")); d < apart && s == "danger" {
						t.Errorf("%s %s dark=%v: danger %s is only %.3f from action %s",
							id, a, m.Dark, m.Get(s).Hex(), d, m.Get("action").Hex())
					}
				}
				// Material's primary is the same colour as the app's action.
				if p := m.Get("primary"); p != m.Get("action") {
					t.Errorf("%s %s dark=%v: Material primary %s isn't action %s", id, a, m.Dark, p.Hex(), m.Get("action").Hex())
				}
			}
			if t.Failed() {
				return
			}
		}
	}
}

func TestScalesGetDarker(t *testing.T) {
	for _, id := range IDs() {
		l, _ := Find(id)
		th, _ := Build(l, "")
		for _, s := range th.Scales {
			cs := s.Scale.Colors()
			for i := 1; i < len(cs); i++ {
				if cs[i].Luminance() >= cs[i-1].Luminance() {
					t.Errorf("%s %s: step %d (%s) isn't darker than step %d (%s)",
						id, s.Name, color.Steps[i], cs[i].Hex(), color.Steps[i-1], cs[i-1].Hex())
				}
			}
		}
	}
}

// Every Material colour role has to be set: a role left out shows the
// framework's default purple.
func TestMaterialRolesComplete(t *testing.T) {
	compose := []string{"primary", "onPrimary", "primaryContainer", "onPrimaryContainer", "inversePrimary", "secondary", "onSecondary", "secondaryContainer", "onSecondaryContainer", "tertiary", "onTertiary", "tertiaryContainer", "onTertiaryContainer", "background", "onBackground", "surface", "onSurface", "surfaceVariant", "onSurfaceVariant", "surfaceTint", "inverseSurface", "inverseOnSurface", "error", "onError", "errorContainer", "onErrorContainer", "outline", "outlineVariant", "scrim", "surfaceBright", "surfaceContainer", "surfaceContainerHigh", "surfaceContainerHighest", "surfaceContainerLow", "surfaceContainerLowest", "surfaceDim", "primaryFixed", "primaryFixedDim", "onPrimaryFixed", "onPrimaryFixedVariant", "secondaryFixed", "secondaryFixedDim", "onSecondaryFixed", "onSecondaryFixedVariant", "tertiaryFixed", "tertiaryFixedDim", "onTertiaryFixed", "onTertiaryFixedVariant"}
	l, _ := Find("neutral")
	th, _ := Build(l, "")
	for _, m := range []Mode{th.Light, th.Dark} {
		have := map[string]int{}
		for _, r := range m.Material {
			have[r.Name]++
		}
		for _, name := range append(compose, "shadow") {
			if have[name] != 1 {
				t.Errorf("material role %s is set %d times", name, have[name])
			}
		}
		if len(m.Material) != len(compose)+1 {
			t.Errorf("%d material roles, want %d", len(m.Material), len(compose)+1)
		}
	}
	if n := len(th.MaterialType()); n != 15 {
		t.Errorf("%d material type roles, want 15", n)
	}
}

func TestBuildRejects(t *testing.T) {
	l, _ := Find("neutral")
	for _, a := range []string{"#808080", "blue", "#12345"} {
		if _, err := Build(l, a); err == nil {
			t.Errorf("Build(%q) should fail", a)
		}
	}
	if _, err := Find("nope"); err == nil {
		t.Error("Find(nope) should fail")
	}
}

func TestIcons(t *testing.T) {
	all, err := Icons()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) < 60 {
		t.Fatalf("only %d icons", len(all))
	}
	seen := map[string]bool{}
	for _, ic := range all {
		if seen[ic.Name] {
			t.Errorf("%s is listed twice", ic.Name)
		}
		seen[ic.Name] = true
		if ic.Name[0] < 'a' || ic.Name[0] > 'z' {
			t.Errorf("%s should start with a lower-case letter", ic.Name)
		}
	}
}

func hueDiff(a, b float64) float64 { return math.Abs(math.Mod(a-b+540, 360) - 180) }

func TestColorTheory(t *testing.T) {
	for _, id := range IDs() {
		l, _ := Find(id)
		th, _ := Build(l, "")
		accent := th.Accent.OKLCH().H
		if d := hueDiff(th.Scale("tertiary").Hue, accent); math.Abs(d-math.Min(harmonies[l.Harmony], 360-harmonies[l.Harmony])) > 0.5 {
			t.Errorf("%s: tertiary is %.1f degrees from the accent, want %s (%.0f)", id, d, l.Harmony, harmonies[l.Harmony])
		}
		// Status colours lean towards the accent but stay what they are.
		bands := map[string][2]float64{"danger": {18, 40}, "success": {135, 165}, "warning": {50, 85}, "info": {225, 265}}
		for name, b := range bands {
			if h := th.Scale(name).Hue; h < b[0] || h > b[1] {
				t.Errorf("%s: %s hue %.1f left its band %v", id, name, h, b)
			}
		}
		// Dark mode mutes the accent: the dark action holds less colour
		// than the full accent would at the same lightness.
		act := th.Dark.Get("action").OKLCH()
		if full := th.Scale("accent").At(act.L).OKLCH(); act.C > full.C-0.005 {
			t.Errorf("%s: dark action chroma %.3f isn't below the full accent's %.3f", id, act.C, full.C)
		}
	}
	if h := harmonize(25, 150, 18, 40); h != 40 {
		t.Errorf("red next to a green accent: %.1f, want 40 (turned 15, capped by the band)", h)
	}
	if h := harmonize(250, 222, 225, 265); h != 236 {
		t.Errorf("info next to a cyan accent: %.1f, want 236 (half the 28 degrees)", h)
	}
	if h := harmonize(25, 33, 18, 40); h != 18 {
		t.Errorf("danger next to a coral accent: %.1f, want 18 (turned away, capped by the band)", h)
	}
}
