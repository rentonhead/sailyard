package emit

import (
	"fmt"
	"strings"

	"github.com/rentonhead/sailyard/internal/ui/theme"
)

func kotlinFamily(t theme.Theme, heading bool) string {
	switch systemDesign(t, heading) {
	case "serif":
		return "FontFamily.Serif"
	case "monospaced":
		return "FontFamily.Monospace"
	}
	return "FontFamily.Default"
}

func sp(v float64) string {
	if v < 0 {
		return "(" + num(v) + ").sp"
	}
	return num(v) + ".sp"
}

// Compose writes a Material 3 theme for Jetpack Compose, the colours
// Material doesn't have, buttons and a tab bar. pkg is the Kotlin package,
// such as com.example.app.ui.theme.
func Compose(t theme.Theme, pkg string) []File {
	var b strings.Builder
	w := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }
	w("%s// Needs androidx.compose.material3 1.4 or later for the fixed colour roles.\n\npackage %s\n\n", header(t, "//"), pkg)
	w(`import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Shapes
import androidx.compose.material3.Typography
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.Immutable
import androidx.compose.runtime.ReadOnlyComposable
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

/** The app's colours, including the ones Material's ColorScheme doesn't have. */
@Immutable
data class AppColors(
`)
	for _, r := range t.Light.Roles {
		w("    val %s: Color,\n", r.Name)
	}
	w(")\n")
	for _, m := range []theme.Mode{t.Light, t.Dark} {
		w("\nval %sAppColors = AppColors(\n", map[bool]string{false: "Light", true: "Dark"}[m.Dark])
		for _, r := range m.Roles {
			w("    %s = Color(%s),\n", r.Name, argb(r))
		}
		w(")\n")
	}
	for _, m := range []theme.Mode{t.Light, t.Dark} {
		fn := map[bool]string{false: "lightColorScheme", true: "darkColorScheme"}[m.Dark]
		w("\nprivate val %sScheme = %s(\n", map[bool]string{false: "Light", true: "Dark"}[m.Dark], fn)
		for _, r := range m.Material {
			if r.Name == "shadow" {
				continue
			}
			w("    %s = Color(%s),\n", r.Name, argb(r))
		}
		w(")\n")
	}
	w("\n/** Spacing on a 4-point grid: s4 is 16.dp. */\nobject AppSpace {\n")
	for _, s := range t.Space {
		w("    val s%s = %s.dp\n", s.Name, num(s.Value))
	}
	w("}\n\nobject AppRadius {\n")
	for _, s := range t.Radius {
		w("    val %s = %s.dp\n", s.Name, num(s.Value))
	}
	w("}\n\nobject AppSize {\n    /** Height of fields and medium buttons. */\n    val control = %s.dp\n", num(t.Control))
	w("    val controlSmall = %s.dp\n    val controlLarge = %s.dp\n}\n\n", num(t.ControlSmall), num(t.ControlLarge))
	lang := t.Language
	caps := func(s string) string { return strings.ToUpper(s[:1]) + s[1:] }
	w(`enum class AppPrimaryButton { Solid, Gradient, Raised }

enum class AppFieldLook { Filled, Outlined, Underlined }

enum class AppDepth { Border, Shadow, Both }

`)
	w("/**\n * How the %s design language draws components. Change a value here to\n * restyle every component that reads it.\n */\nobject AppLook {\n", lang.Name)
	w("    /** The main button: one colour, a gradient of two neighbouring hues, or one colour on a soft shadow of itself. */\n")
	w("    val primaryButton = AppPrimaryButton.%s\n", caps(lang.Buttons.Primary))
	w("    val buttonWeight = FontWeight(%d)\n", lang.Buttons.Weight)
	w("    val field = AppFieldLook.%s\n", caps(lang.Fields))
	w("    /** How cards stand off the page. */\n    val depth = AppDepth.%s\n}\n\n", caps(lang.Depth))
	w("val AppShapes = Shapes(\n")
	for i, n := range []string{"extraSmall", "small", "medium", "large", "extraLarge"} {
		w("    %s = RoundedCornerShape(%s.dp),\n", n, num(t.Radius[i].Value))
	}
	w(")\n\n")
	if t.ButtonRadius < 0 {
		w("/** Buttons are pill-shaped in this design language. */\nval AppButtonShape = RoundedCornerShape(percent = 50)\n\n")
	} else {
		w("val AppButtonShape = RoundedCornerShape(%s.dp)\n\n", num(t.ButtonRadius))
	}
	w("// The design language's fonts are %s. Until they're added as font\n", fontsList(t))
	w("// resources, the system font is used.\n")
	w("private val HeadingFont = %s\nprivate val BodyFont = %s\n\n", kotlinFamily(t, true), kotlinFamily(t, false))
	w("val AppTypography = Typography(\n")
	for _, s := range t.MaterialType() {
		fam := "BodyFont"
		if s.Heading {
			fam = "HeadingFont"
		}
		w("    %s = TextStyle(fontFamily = %s, fontWeight = FontWeight(%d), fontSize = %s, lineHeight = %s, letterSpacing = %s),\n",
			s.Name, fam, s.Weight, sp(s.Size), sp(s.LineHeight), sp(s.Tracking))
	}
	w(")\n\n")
	w(`val LocalAppColors = staticCompositionLocalOf { LightAppColors }

object AppTheme {
    /** The app's colours: AppTheme.colors.action, AppTheme.colors.textMuted… */
    val colors: AppColors
        @Composable
        @ReadOnlyComposable
        get() = LocalAppColors.current
}

/** Wrap the app's content in this, once, at the root. */
@Composable
fun AppTheme(
    darkTheme: Boolean = isSystemInDarkTheme(),
    content: @Composable () -> Unit,
) {
    CompositionLocalProvider(LocalAppColors provides if (darkTheme) DarkAppColors else LightAppColors) {
        MaterialTheme(
            colorScheme = if (darkTheme) DarkScheme else LightScheme,
            typography = AppTypography,
            shapes = AppShapes,
            content = content,
        )
    }
}
`)
	components := header(t, "//") + "\npackage " + pkg + "\n" + composeComponents
	return []File{
		{"AppTheme.kt", b.String()},
		{"AppComponents.kt", components},
	}
}
