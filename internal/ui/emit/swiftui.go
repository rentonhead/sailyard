package emit

import (
	"fmt"
	"strings"

	"github.com/rentonhead/sailyard/internal/ui/color"
	"github.com/rentonhead/sailyard/internal/ui/theme"
)

func swiftHex(c color.RGB) string { return "0x" + strings.TrimPrefix(c.Hex(), "#") }

func swiftWeight(w int) string {
	return map[int]string{100: ".ultraLight", 200: ".thin", 300: ".light", 400: ".regular", 500: ".medium", 600: ".semibold", 700: ".bold", 800: ".heavy", 900: ".black"}[w]
}

func num(v float64) string {
	s := fmt.Sprintf("%.2f", v)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	if s == "-0" {
		return "0"
	}
	return s
}

// systemDesign says which system font design a text style falls back to
// until the brand fonts are added.
func systemDesign(t theme.Theme, heading bool) string {
	switch t.Language.Fonts.Fallback {
	case "rounded":
		return "rounded"
	case "serif", "mono":
		if heading {
			return map[string]string{"serif": "serif", "mono": "monospaced"}[t.Language.Fonts.Fallback]
		}
	}
	return "default"
}

func fontsList(t theme.Theme) string {
	f := t.Language.Fonts
	if f.Heading == f.Body {
		return f.Body
	}
	return f.Heading + " and " + f.Body
}

// SwiftUI writes the theme for a SwiftUI app.
func SwiftUI(t theme.Theme) []File {
	var b strings.Builder
	w := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }
	w("%s\nimport SwiftUI\nimport UIKit\n\n", header(t, "//"))
	w("// MARK: - Colours\n\n")
	w("/// The app's colours. Each one has a light and a dark value and follows\n/// the system appearance. Use these instead of writing colours in views.\nenum AppColor {\n")
	for i, r := range t.Light.Roles {
		d := t.Dark.Roles[i]
		if r.Alpha < 1 {
			w("    static let %s = Color(light: %s, dark: %s, lightAlpha: %s, darkAlpha: %s)\n", r.Name, swiftHex(r.Color), swiftHex(d.Color), num(r.Alpha), num(d.Alpha))
		} else {
			w("    static let %s = Color(light: %s, dark: %s)\n", r.Name, swiftHex(r.Color), swiftHex(d.Color))
		}
	}
	w("}\n\n")
	w(`extension Color {
    /// A colour that switches between two sRGB values with the appearance.
    init(light: UInt32, dark: UInt32, lightAlpha: Double = 1, darkAlpha: Double = 1) {
        self.init(uiColor: UIColor { traits in
            let isDark = traits.userInterfaceStyle == .dark
            let hex = isDark ? dark : light
            return UIColor(
                red: CGFloat((hex >> 16) & 0xff) / 255,
                green: CGFloat((hex >> 8) & 0xff) / 255,
                blue: CGFloat(hex & 0xff) / 255,
                alpha: isDark ? darkAlpha : lightAlpha
            )
        })
    }
}

`)
	w("// MARK: - Type\n\n")
	w("/// The type scale. Every style scales with Dynamic Type.\nenum AppFont {\n")
	w("    /// Turn this on once %s are added to the app (font files in the\n", fontsList(t))
	w("    /// target and listed under UIAppFonts in Info.plist). Until then the\n")
	w("    /// system font is used at Apple's standard sizes.\n")
	w("    static let brandFonts = false\n\n")
	for _, s := range t.Text {
		family := t.Language.Fonts.Body
		if s.Heading {
			family = t.Language.Fonts.Heading
		}
		w("    static var %s: Font { make(%q, size: %s, weight: %s, style: .%s, design: .%s) }\n",
			s.Name, family, num(s.Size), swiftWeight(s.Weight), s.Apple, systemDesign(t, s.Heading))
	}
	w(`
    private static func make(_ family: String, size: CGFloat, weight: Font.Weight, style: Font.TextStyle, design: Font.Design) -> Font {
        if brandFonts {
            return .custom(family, size: size, relativeTo: style).weight(weight)
        }
        return .system(style, design: design, weight: weight)
    }
}

/// A text style with its letter spacing: ` + "`Text(\"Hello\").appFont(.title)`" + `.
enum AppText: CaseIterable {
`)
	var names []string
	for _, s := range t.Text {
		names = append(names, s.Name)
	}
	w("    case %s\n\n    var font: Font {\n        switch self {\n", strings.Join(names, ", "))
	for _, s := range t.Text {
		w("        case .%s: AppFont.%s\n", s.Name, s.Name)
	}
	w("        }\n    }\n\n    /// Letter spacing in points.\n    var tracking: CGFloat {\n        switch self {\n")
	for _, s := range t.Text {
		if s.Tracking != 0 {
			w("        case .%s: %s\n", s.Name, num(s.Tracking))
		}
	}
	w("        default: 0\n        }\n    }\n}\n\n")
	w(`extension View {
    /// Sets one of the app's text styles, with its letter spacing.
    func appFont(_ style: AppText) -> some View {
        font(style.font).tracking(style.tracking)
    }
}

`)
	w("// MARK: - Spacing, corners and sizes\n\n")
	w("/// Spacing on a 4-point grid: s4 is 16 points.\nenum AppSpace {\n")
	for _, s := range t.Space {
		w("    static let s%s: CGFloat = %s\n", s.Name, num(s.Value))
	}
	w("}\n\nenum AppRadius {\n")
	for _, s := range t.Radius {
		w("    static let %s: CGFloat = %s\n", s.Name, num(s.Value))
	}
	button := num(t.ButtonRadius)
	if t.ButtonRadius < 0 {
		button = "999 // pill-shaped"
	}
	w("    static let button: CGFloat = %s\n}\n\n", button)
	w("enum AppSize {\n    /// Height of buttons and fields.\n    static let control: CGFloat = %s\n", num(t.Control))
	w("    /// The smallest tap area Apple recommends.\n    static let minTapTarget: CGFloat = 44\n}\n\n")

	w("// MARK: - Cards\n\n")
	w("extension View {\n    /// A card: the raised surface with this design language's corners and depth.\n")
	w("    func appCard(padding: CGFloat = AppSpace.s4) -> some View {\n")
	w("        self\n            .padding(padding)\n            .background(AppColor.surface, in: RoundedRectangle(cornerRadius: AppRadius.lg, style: .continuous))\n")
	if t.Language.Depth != "shadow" {
		w("            .overlay(RoundedRectangle(cornerRadius: AppRadius.lg, style: .continuous).strokeBorder(AppColor.border, lineWidth: 1))\n")
	}
	if t.Language.Depth != "border" {
		w("            .shadow(color: .black.opacity(0.08), radius: %s, y: %s)\n", map[string]string{"shadow": "12", "both": "4"}[t.Language.Depth], map[string]string{"shadow": "4", "both": "1"}[t.Language.Depth])
	}
	w("    }\n}\n")

	return []File{
		{"Theme/AppTheme.swift", b.String()},
		{"Theme/AppButtonStyle.swift", swiftButtons(t)},
		{"Theme/AppIcon.swift", swiftIcons(t)},
	}
}

func swiftButtons(t theme.Theme) string {
	return header(t, "//") + `
import SwiftUI

/// The app's buttons. Use them through the shortcuts at the bottom:
///
///     Button("Continue") { … }.buttonStyle(.appPrimary)
///     Button("Delete account", role: .destructive) { … }.buttonStyle(.appDestructive)
struct AppButtonStyle: ButtonStyle {
    enum Kind { case primary, secondary, ghost, destructive }

    var kind: Kind = .primary
    /// Stretch to the width of the container, as main actions at the
    /// bottom of a screen usually do.
    var fullWidth = false

    @Environment(\.isEnabled) private var isEnabled

    func makeBody(configuration: Configuration) -> some View {
        let shape = RoundedRectangle(cornerRadius: AppRadius.button, style: .continuous)
        configuration.label
            .font(AppFont.headline)
            .lineLimit(1)
            .padding(.horizontal, AppSpace.s5)
            .frame(maxWidth: fullWidth ? .infinity : nil, minHeight: AppSize.control)
            .foregroundStyle(foreground)
            .background(background(pressed: configuration.isPressed), in: shape)
            .overlay {
                if kind == .secondary {
                    shape.strokeBorder(AppColor.borderStrong, lineWidth: 1)
                }
            }
            .contentShape(shape)
            .opacity(isEnabled ? 1 : 0.4)
            .animation(.easeOut(duration: 0.12), value: configuration.isPressed)
    }

    private var foreground: Color {
        switch kind {
        case .primary: AppColor.onAction
        case .secondary: AppColor.text
        case .ghost: AppColor.link
        case .destructive: AppColor.onDanger
        }
    }

    private func background(pressed: Bool) -> Color {
        switch kind {
        case .primary: pressed ? AppColor.actionPressed : AppColor.action
        case .secondary: pressed ? AppColor.surfaceMuted : AppColor.surface
        case .ghost: pressed ? AppColor.actionSubtle : .clear
        case .destructive: pressed ? AppColor.danger.opacity(0.85) : AppColor.danger
        }
    }
}

extension ButtonStyle where Self == AppButtonStyle {
    static var appPrimary: AppButtonStyle { AppButtonStyle(kind: .primary) }
    static var appSecondary: AppButtonStyle { AppButtonStyle(kind: .secondary) }
    static var appGhost: AppButtonStyle { AppButtonStyle(kind: .ghost) }
    static var appDestructive: AppButtonStyle { AppButtonStyle(kind: .destructive) }
}

/// Use the theme's colours for the system tab bar, navigation bar and
/// controls. Put it once on the root view:
///
///     TabView { … }.appChrome()
///
/// The tab bar itself stays the system's own, so it keeps its platform
/// look, accessibility and iPad behaviour.
extension View {
    func appChrome() -> some View {
        self
            .tint(AppColor.action)
            .background(AppColor.background)
    }
}
`
}
