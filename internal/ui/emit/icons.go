package emit

import (
	"fmt"
	"strings"

	"github.com/rentonhead/sailyard/internal/ui/theme"
)

func swiftIcons(t theme.Theme) string {
	icons, _ := theme.Icons()
	var b strings.Builder
	w := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }
	w("%s\nimport SwiftUI\n\n", header(t, "//"))
	w("/// The app's icons, named by meaning. They're SF Symbols, so they come\n")
	w("/// with the system and follow Dynamic Type and the text weight.\n///\n")
	w("///     Image(icon: .settings)\n///     Label(\"Delete\", icon: .delete)\n")
	w("enum AppIcon: String, CaseIterable {\n")
	for _, ic := range icons {
		w("    case %s = %q\n", ic.Name, ic.SF)
	}
	w("\n    /// The stroke weight of this design language's icons.\n")
	w("    static let weight: Font.Weight = %s\n}\n\n", map[string]string{"light": ".light", "regular": ".regular", "bold": ".semibold"}[t.Language.Icons])
	w(`extension Image {
    init(icon: AppIcon) {
        self.init(systemName: icon.rawValue)
    }
}

extension Label where Title == Text, Icon == Image {
    init(_ title: LocalizedStringKey, icon: AppIcon) {
        self.init(title, systemImage: icon.rawValue)
    }
}
`)
	return b.String()
}

func flutterIcons(t theme.Theme) string {
	icons, _ := theme.Icons()
	var b strings.Builder
	w := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }
	w("%s\nimport 'package:flutter/material.dart';\n\n", header(t, "//"))
	w("/// The app's icons, named by meaning: `Icon(AppIcons.settings)`.\n")
	w("/// They come from Flutter's built-in Material icons, so nothing extra is\n")
	w("/// bundled (pubspec.yaml needs `uses-material-design: true`).\n")
	w("abstract final class AppIcons {\n")
	for _, ic := range icons {
		w("  static const IconData %s = Icons.%s;\n", ic.Name, ic.Flutter)
	}
	w("}\n")
	return b.String()
}
