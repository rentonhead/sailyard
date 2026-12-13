package emit

import (
	"fmt"
	"strings"

	"github.com/rentonhead/sailyard/internal/ui/theme"
)

// argb is a colour as a 0xAARRGGBB literal, used by Dart and Kotlin.
func argb(r theme.Role) string {
	a := int(r.Alpha*255 + 0.5)
	return fmt.Sprintf("0x%02X%s", a, strings.ToUpper(strings.TrimPrefix(r.Color.Hex(), "#")))
}

// flutterDeprecated are ColorScheme parameters Flutter has deprecated.
var flutterDeprecated = map[string]bool{"background": true, "onBackground": true, "surfaceVariant": true}

// flutterName maps Compose's role names to Flutter's where they differ.
func flutterName(n string) string {
	if n == "inverseOnSurface" {
		return "onInverseSurface"
	}
	return n
}

func dartFamily(t theme.Theme, heading bool) string {
	switch systemDesign(t, heading) {
	case "serif":
		return "_serif"
	case "monospaced":
		return "_mono"
	}
	return "null"
}

// Flutter writes a ThemeData for light and dark mode, a ThemeExtension
// with the colours Material doesn't have, and an AppButton.
func Flutter(t theme.Theme) []File {
	var b strings.Builder
	w := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }
	w("%s\nimport 'package:flutter/foundation.dart';\nimport 'package:flutter/material.dart';\n\n", header(t, "//"))

	// The colour extension.
	w("/// The app's colours. Read them with `AppColors.of(context)`.\n")
	w("@immutable\nclass AppColors extends ThemeExtension<AppColors> {\n  const AppColors({\n")
	for _, r := range t.Light.Roles {
		w("    required this.%s,\n", r.Name)
	}
	w("  });\n\n")
	for _, r := range t.Light.Roles {
		w("  final Color %s;\n", r.Name)
	}
	for _, m := range []theme.Mode{t.Light, t.Dark} {
		w("\n  static const %s = AppColors(\n", map[bool]string{false: "light", true: "dark"}[m.Dark])
		for _, r := range m.Roles {
			w("    %s: Color(%s),\n", r.Name, argb(r))
		}
		w("  );\n")
	}
	w("\n  static AppColors of(BuildContext context) => Theme.of(context).extension<AppColors>()!;\n\n")
	w("  @override\n  AppColors copyWith({\n")
	for _, r := range t.Light.Roles {
		w("    Color? %s,\n", r.Name)
	}
	w("  }) {\n    return AppColors(\n")
	for _, r := range t.Light.Roles {
		w("      %s: %s ?? this.%s,\n", r.Name, r.Name, r.Name)
	}
	w("    );\n  }\n\n  @override\n  AppColors lerp(AppColors? other, double t) {\n    if (other == null) return this;\n    return AppColors(\n")
	for _, r := range t.Light.Roles {
		w("      %s: Color.lerp(%s, other.%s, t)!,\n", r.Name, r.Name, r.Name)
	}
	w("    );\n  }\n}\n\n")

	w("/// Spacing on a 4-point grid: s4 is 16.\nabstract final class AppSpace {\n")
	for _, s := range t.Space {
		w("  static const double s%s = %s;\n", s.Name, num(s.Value))
	}
	w("}\n\nabstract final class AppRadius {\n")
	for _, s := range t.Radius {
		w("  static const double %s = %s;\n", s.Name, num(s.Value))
	}
	button := num(t.ButtonRadius)
	if t.ButtonRadius < 0 {
		button = "999" // pill
	}
	w("  static const double button = %s;\n}\n\n", button)
	w("abstract final class AppSize {\n  /// Height of fields and medium buttons.\n  static const double control = %s;\n", num(t.Control))
	w("  static const double controlSmall = %s;\n  static const double controlLarge = %s;\n}\n\n", num(t.ControlSmall), num(t.ControlLarge))
	lang := t.Language
	w(`enum AppPrimaryButton { solid, gradient, raised }

enum AppFieldLook { filled, outlined, underlined }

enum AppDepth { border, shadow, both }

`)
	w("/// How the %s design language draws components. Change a value here to\n/// restyle every component that reads it.\n", lang.Name)
	w("abstract final class AppLook {\n")
	w("  /// The main button: one colour, a gradient of two neighbouring hues, or\n  /// one colour on a soft shadow of itself.\n")
	w("  static const primaryButton = AppPrimaryButton.%s;\n", lang.Buttons.Primary)
	w("  static const buttonWeight = FontWeight.w%d;\n", lang.Buttons.Weight)
	w("  static const field = AppFieldLook.%s;\n", lang.Fields)
	w("  /// How cards stand off the page.\n  static const depth = AppDepth.%s;\n}\n\n", lang.Depth)

	w("abstract final class AppTheme {\n")
	w("  /// Turn this on once %s are added to the app (font files listed\n", fontsList(t))
	w("  /// under flutter: fonts: in pubspec.yaml). Until then the system font is used.\n")
	w("  static const brandFonts = false;\n\n")
	w("  static ThemeData get light => _build(_lightScheme, AppColors.light);\n")
	w("  static ThemeData get dark => _build(_darkScheme, AppColors.dark);\n\n")
	for _, m := range []theme.Mode{t.Light, t.Dark} {
		name := map[bool]string{false: "_lightScheme", true: "_darkScheme"}[m.Dark]
		w("  static const %s = ColorScheme(\n    brightness: Brightness.%s,\n", name, map[bool]string{false: "light", true: "dark"}[m.Dark])
		for _, r := range m.Material {
			if flutterDeprecated[r.Name] {
				continue
			}
			w("    %s: Color(%s),\n", flutterName(r.Name), argb(r))
		}
		w("  );\n\n")
	}
	w("  static String? get _serif => defaultTargetPlatform == TargetPlatform.iOS ? 'Georgia' : 'serif';\n")
	w("  static String? get _mono => defaultTargetPlatform == TargetPlatform.iOS ? 'Menlo' : 'monospace';\n\n")
	w("  static TextTheme get _textTheme => TextTheme(\n")
	for _, s := range t.MaterialType() {
		fam := dartFamily(t, s.Heading)
		brand := t.Language.Fonts.Body
		if s.Heading {
			brand = t.Language.Fonts.Heading
		}
		w("        %s: TextStyle(fontFamily: brandFonts ? %q : %s, fontSize: %s, height: %s, fontWeight: FontWeight.w%d, letterSpacing: %s),\n",
			s.Name, brand, fam, num(s.Size), fmt.Sprintf("%.3f", s.LineHeight/s.Size), s.Weight, num(s.Tracking))
	}
	w("      );\n\n")
	buttonShape := "RoundedRectangleBorder(borderRadius: BorderRadius.circular(AppRadius.button))"
	if t.ButtonRadius < 0 {
		buttonShape = "const StadiumBorder()"
	}
	w(`  /// The line or border of text fields.
  static InputBorder _fieldBorder(Color color, double width) {
    final side = BorderSide(color: color, width: width);
    return switch (AppLook.field) {
      AppFieldLook.outlined => OutlineInputBorder(borderRadius: BorderRadius.circular(AppRadius.sm), borderSide: side),
      AppFieldLook.filled => UnderlineInputBorder(
          borderRadius: const BorderRadius.vertical(top: Radius.circular(AppRadius.sm)),
          borderSide: side,
        ),
      AppFieldLook.underlined => UnderlineInputBorder(borderRadius: BorderRadius.zero, borderSide: side),
    };
  }

  static ThemeData _build(ColorScheme scheme, AppColors colors) {
    final text = _textTheme;
    final buttonShape = %s;
    const buttonSize = Size(64, AppSize.control);
    final buttonText = text.bodyLarge?.copyWith(fontWeight: AppLook.buttonWeight);
    return ThemeData(
      useMaterial3: true,
      colorScheme: scheme,
      scaffoldBackgroundColor: colors.background,
      textTheme: text,
      extensions: [colors],
      // iOS has no ripple: a pressed control just darkens.
      splashFactory: defaultTargetPlatform == TargetPlatform.iOS ? NoSplash.splashFactory : null,
      filledButtonTheme: FilledButtonThemeData(
        style: FilledButton.styleFrom(
          minimumSize: buttonSize,
          shape: buttonShape,
          textStyle: buttonText,
          backgroundColor: colors.action,
          foregroundColor: colors.onAction,
        ),
      ),
      outlinedButtonTheme: OutlinedButtonThemeData(
        style: OutlinedButton.styleFrom(
          minimumSize: buttonSize,
          shape: buttonShape,
          textStyle: buttonText,
          foregroundColor: colors.text,
          side: BorderSide(color: colors.borderStrong),
        ),
      ),
      textButtonTheme: TextButtonThemeData(
        style: TextButton.styleFrom(
          minimumSize: buttonSize,
          shape: buttonShape,
          textStyle: buttonText,
          foregroundColor: colors.link,
        ),
      ),
      cardTheme: CardThemeData(
        color: colors.surface,
        surfaceTintColor: Colors.transparent,
        elevation: switch (AppLook.depth) {
          AppDepth.shadow => 2,
          AppDepth.both => 0.5,
          AppDepth.border => 0,
        },
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(AppRadius.lg),
          side: AppLook.depth == AppDepth.shadow ? BorderSide.none : BorderSide(color: colors.border),
        ),
      ),
      inputDecorationTheme: InputDecorationThemeData(
        filled: AppLook.field != AppFieldLook.underlined,
        fillColor: AppLook.field == AppFieldLook.filled ? colors.surfaceMuted : colors.surface,
        contentPadding: EdgeInsets.symmetric(
          horizontal: AppLook.field == AppFieldLook.underlined ? 0 : AppSpace.s3,
          vertical: AppSpace.s3,
        ),
        hintStyle: text.bodyLarge?.copyWith(color: colors.textMuted),
        helperStyle: text.bodySmall?.copyWith(color: colors.textMuted),
        errorStyle: text.bodySmall?.copyWith(color: colors.onDangerSubtle),
        enabledBorder: _fieldBorder(colors.borderStrong, 1),
        focusedBorder: _fieldBorder(colors.focus, 2),
        errorBorder: _fieldBorder(colors.danger, 2),
        focusedErrorBorder: _fieldBorder(colors.danger, 2),
        disabledBorder: _fieldBorder(colors.border, 1),
      ),
      listTileTheme: ListTileThemeData(
        iconColor: colors.onActionSubtle,
        textColor: colors.text,
        titleTextStyle: text.bodyLarge?.copyWith(color: colors.text),
        subtitleTextStyle: text.bodyMedium?.copyWith(color: colors.textMuted),
        leadingAndTrailingTextStyle: text.bodyLarge?.copyWith(color: colors.textMuted),
        minTileHeight: 48,
      ),
      navigationBarTheme: NavigationBarThemeData(
        backgroundColor: colors.surface,
        indicatorColor: colors.actionSubtle,
        iconTheme: WidgetStateProperty.resolveWith(
          (states) => IconThemeData(
            color: states.contains(WidgetState.selected) ? colors.onActionSubtle : colors.textMuted,
          ),
        ),
        labelTextStyle: WidgetStateProperty.resolveWith(
          (states) => text.labelMedium?.copyWith(
            color: states.contains(WidgetState.selected) ? colors.text : colors.textMuted,
          ),
        ),
      ),
      dividerTheme: DividerThemeData(color: colors.border, thickness: 1),
    );
  }
}
`, buttonShape)

	buttons := header(t, "//") + flutterButton
	components := header(t, "//") + flutterComponents
	return []File{
		{"lib/theme/app_theme.dart", b.String()},
		{"lib/theme/app_button.dart", buttons},
		{"lib/theme/app_components.dart", components},
		{"lib/theme/app_icons.dart", flutterIcons(t)},
	}
}
