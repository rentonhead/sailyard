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
	w("enum AppSize {\n    /// Height of fields and medium buttons.\n    static let control: CGFloat = %s\n", num(t.Control))
	w("    static let controlSmall: CGFloat = %s\n    static let controlLarge: CGFloat = %s\n", num(t.ControlSmall), num(t.ControlLarge))
	w("    /// The smallest tap area Apple recommends.\n    static let minTapTarget: CGFloat = 44\n}\n\n")

	lang := t.Language
	w("// MARK: - Look\n\n")
	w("/// How the %s design language draws components. Change a value here\n/// to restyle every component that reads it.\n", lang.Name)
	w(`enum AppLook {
    enum PrimaryButton { case solid, gradient, raised }
    enum Press { case darken, scale, fade }
    enum Field { case filled, outlined, underlined }
    enum Depth { case border, shadow, both }

`)
	w("    /// The main button: one colour, a gradient of two neighbouring hues,\n    /// or one colour on a soft shadow of itself.\n")
	w("    static let primaryButton: PrimaryButton = .%s\n", lang.Buttons.Primary)
	w("    /// What a button does while it's held down. With Reduce Motion on,\n    /// .scale darkens instead.\n")
	w("    static let press: Press = .%s\n", lang.Buttons.Press)
	w("    static let buttonWeight: Font.Weight = %s\n", swiftWeight(lang.Buttons.Weight))
	w("    static let field: Field = .%s\n", lang.Fields)
	w("    /// How cards stand off the page.\n    static let depth: Depth = .%s\n}\n\n", lang.Depth)

	w(`// MARK: - Cards

extension View {
    /// A card: the raised surface with this design language's corners and depth.
    func appCard(padding: CGFloat = AppSpace.s4) -> some View {
        let shape = RoundedRectangle(cornerRadius: AppRadius.lg, style: .continuous)
        let border = AppLook.depth != .shadow
        let shadow = AppLook.depth != .border
        return self
            .padding(padding)
            .background(AppColor.surface, in: shape)
            .overlay { if border { shape.strokeBorder(AppColor.border, lineWidth: 1) } }
            .shadow(color: .black.opacity(shadow ? 0.08 : 0), radius: AppLook.depth == .both ? 4 : 12, y: AppLook.depth == .both ? 1 : 4)
    }
}
`)

	return []File{
		{"Theme/AppTheme.swift", b.String()},
		{"Theme/AppButtonStyle.swift", swiftButtons(t)},
		{"Theme/AppComponents.swift", header(t, "//") + swiftComponents},
		{"Theme/AppIcon.swift", swiftIcons(t)},
	}
}

func swiftButtons(t theme.Theme) string {
	return header(t, "//") + `
import SwiftUI

/// The app's buttons: five variants in three sizes. The design language
/// decides the corners, how the primary button is drawn and how a button
/// reacts to a press (see AppLook).
///
///     Button("Continue") { … }.buttonStyle(.appPrimary)
///     Button("Not now") { … }.buttonStyle(.appGhost)
///     Button("Delete account", role: .destructive) { … }.buttonStyle(.appDestructive)
///     Button("Add", systemImage: AppIcon.add.rawValue) { … }
///         .buttonStyle(AppButtonStyle(.tonal, size: .small))
struct AppButtonStyle: ButtonStyle {
    enum Variant {
        /// The one main action on a screen.
        case primary
        /// A light fill of the accent: a second action that still stands out.
        case tonal
        /// A border and no fill: a second action that stays quiet.
        case outline
        /// Text only: the least important actions, such as "Not now".
        case ghost
        /// Deletes or ends something.
        case destructive
    }

    enum Size { case small, medium, large }

    var variant: Variant
    var size: Size
    /// Stretch to the width of the container, as main actions at the
    /// bottom of a screen usually do.
    var fullWidth: Bool

    init(_ variant: Variant = .primary, size: Size = .medium, fullWidth: Bool = false) {
        self.variant = variant
        self.size = size
        self.fullWidth = fullWidth
    }

    @Environment(\.isEnabled) private var isEnabled
    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    func makeBody(configuration: Configuration) -> some View {
        let pressed = configuration.isPressed
        let shape = RoundedRectangle(cornerRadius: AppRadius.button, style: .continuous)
        let press = AppLook.press == .scale && reduceMotion ? .darken : AppLook.press
        let raised = variant == .primary && AppLook.primaryButton == .raised
        configuration.label
            .font(size == .small ? AppFont.subhead : AppFont.body)
            .fontWeight(AppLook.buttonWeight)
            .lineLimit(1)
            .padding(.horizontal, size == .small ? AppSpace.s3 : size == .medium ? AppSpace.s5 : AppSpace.s6)
            .frame(maxWidth: fullWidth ? .infinity : nil, minHeight: height)
            .foregroundStyle(foreground)
            .background { background(pressed: pressed && press == .darken).clipShape(shape) }
            .overlay {
                if variant == .outline {
                    shape.strokeBorder(AppColor.borderStrong, lineWidth: 1)
                }
            }
            .shadow(color: raised ? AppColor.actionShadow : .clear, radius: pressed ? 4 : 12, y: pressed ? 2 : 6)
            .scaleEffect(press == .scale && pressed ? 0.96 : 1)
            .opacity(!isEnabled ? 0.4 : press == .fade && pressed ? 0.7 : 1)
            // Small buttons keep a tap area of at least 44 points.
            .padding(.vertical, max(0, (AppSize.minTapTarget - height) / 2))
            .contentShape(Rectangle())
            .animation(reduceMotion ? nil : .easeOut(duration: 0.12), value: pressed)
    }

    private var height: CGFloat {
        switch size {
        case .small: AppSize.controlSmall
        case .medium: AppSize.control
        case .large: AppSize.controlLarge
        }
    }

    private var foreground: Color {
        switch variant {
        case .primary: AppColor.onAction
        case .tonal: AppColor.onActionSubtle
        case .outline: AppColor.text
        case .ghost: AppColor.link
        case .destructive: AppColor.onDanger
        }
    }

    @ViewBuilder
    private func background(pressed: Bool) -> some View {
        switch variant {
        case .primary where AppLook.primaryButton == .gradient:
            LinearGradient(colors: [AppColor.action, AppColor.actionGradient], startPoint: .leading, endPoint: .trailing)
                .overlay(Color.black.opacity(pressed ? 0.12 : 0))
        case .primary:
            pressed ? AppColor.actionPressed : AppColor.action
        case .tonal:
            AppColor.actionSubtle.overlay(AppColor.onActionSubtle.opacity(pressed ? 0.1 : 0))
        case .outline:
            pressed ? AppColor.surfaceMuted : AppColor.surface
        case .ghost:
            pressed ? AppColor.actionSubtle : Color.clear
        case .destructive:
            AppColor.danger.overlay(Color.black.opacity(pressed ? 0.12 : 0))
        }
    }
}

extension ButtonStyle where Self == AppButtonStyle {
    static var appPrimary: AppButtonStyle { AppButtonStyle(.primary) }
    static var appTonal: AppButtonStyle { AppButtonStyle(.tonal) }
    static var appOutline: AppButtonStyle { AppButtonStyle(.outline) }
    static var appGhost: AppButtonStyle { AppButtonStyle(.ghost) }
    static var appDestructive: AppButtonStyle { AppButtonStyle(.destructive) }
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
            .tint(AppColor.link)
            .background(AppColor.background)
    }
}
`
}
