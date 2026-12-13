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
	w("}\n\nobject AppSize {\n    /** Height of buttons and fields. */\n    val control = %s.dp\n}\n\n", num(t.Control))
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

const composeComponents = `
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.layout.RowScope
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.material3.Badge
import androidx.compose.material3.BadgedBox
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.NavigationBar
import androidx.compose.material3.NavigationBarItem
import androidx.compose.material3.NavigationBarItemDefaults
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp

enum class AppButtonVariant { Primary, Secondary, Ghost, Destructive }

/** The app's button, in this design language's shape and colours. */
@Composable
fun AppButton(
    text: String,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    variant: AppButtonVariant = AppButtonVariant.Primary,
    enabled: Boolean = true,
    fullWidth: Boolean = false,
) {
    val colors = AppTheme.colors
    val size = modifier
        .heightIn(min = AppSize.control)
        .then(if (fullWidth) Modifier.fillMaxWidth() else Modifier)
    val label: @Composable RowScope.() -> Unit = {
        Text(text, style = MaterialTheme.typography.titleMedium, maxLines = 1, overflow = TextOverflow.Ellipsis)
    }
    when (variant) {
        AppButtonVariant.Primary -> Button(
            onClick = onClick,
            modifier = size,
            enabled = enabled,
            shape = AppButtonShape,
            colors = ButtonDefaults.buttonColors(containerColor = colors.action, contentColor = colors.onAction),
            content = label,
        )
        AppButtonVariant.Secondary -> OutlinedButton(
            onClick = onClick,
            modifier = size,
            enabled = enabled,
            shape = AppButtonShape,
            border = BorderStroke(1.dp, colors.borderStrong),
            colors = ButtonDefaults.outlinedButtonColors(contentColor = colors.text),
            content = label,
        )
        AppButtonVariant.Ghost -> TextButton(
            onClick = onClick,
            modifier = size,
            enabled = enabled,
            shape = AppButtonShape,
            colors = ButtonDefaults.textButtonColors(contentColor = colors.link),
            content = label,
        )
        AppButtonVariant.Destructive -> Button(
            onClick = onClick,
            modifier = size,
            enabled = enabled,
            shape = AppButtonShape,
            colors = ButtonDefaults.buttonColors(containerColor = colors.danger, contentColor = colors.onDanger),
            content = label,
        )
    }
}

/** One tab of AppTabBar. */
data class AppTab(
    val key: String,
    val label: String,
    val icon: @Composable () -> Unit,
    /** A number or short text on the icon; null for none. */
    val badge: String? = null,
)

/** A bottom tab bar: Material's NavigationBar in the theme's colours. */
@Composable
fun AppTabBar(
    tabs: List<AppTab>,
    selected: String,
    onSelect: (String) -> Unit,
    modifier: Modifier = Modifier,
) {
    val colors = AppTheme.colors
    NavigationBar(modifier = modifier, containerColor = colors.surface) {
        tabs.forEach { tab ->
            NavigationBarItem(
                selected = tab.key == selected,
                onClick = { onSelect(tab.key) },
                icon = {
                    if (tab.badge != null) {
                        BadgedBox(badge = { Badge { Text(tab.badge) } }) { tab.icon() }
                    } else {
                        tab.icon()
                    }
                },
                label = { Text(tab.label) },
                colors = NavigationBarItemDefaults.colors(
                    selectedIconColor = colors.onActionSubtle,
                    selectedTextColor = colors.text,
                    indicatorColor = colors.actionSubtle,
                    unselectedIconColor = colors.textMuted,
                    unselectedTextColor = colors.textMuted,
                ),
            )
        }
    }
}
`
