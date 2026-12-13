package emit

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rentonhead/sailyard/internal/ui/theme"
)

func themes(t *testing.T) []theme.Theme {
	t.Helper()
	var out []theme.Theme
	for _, id := range theme.IDs() {
		l, err := theme.Find(id)
		if err != nil {
			t.Fatal(err)
		}
		th, err := theme.Build(l, "")
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, th)
	}
	return out
}

func write(t *testing.T, dir string, files []File) {
	t.Helper()
	for _, f := range files {
		p := filepath.Join(dir, f.Path)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(f.Content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestDTCG(t *testing.T) {
	for _, th := range themes(t) {
		for _, f := range DTCG(th) {
			var v map[string]any
			if err := json.Unmarshal([]byte(f.Content), &v); err != nil {
				t.Fatalf("%s %s: %v", th.Language.ID, f.Path, err)
			}
			if f.Path == "tokens/resolver.json" {
				if v["version"] != "2025.10" || v["resolutionOrder"] == nil {
					t.Errorf("resolver is missing version or resolutionOrder")
				}
				continue
			}
			var walk func(path string, n map[string]any)
			count := 0
			walk = func(path string, n map[string]any) {
				if _, ok := n["$value"]; ok {
					count++
					if n["$type"] == nil {
						t.Errorf("%s: %s has no $type", f.Path, path)
					}
					if n["$type"] == "color" {
						c := n["$value"].(map[string]any)
						if c["colorSpace"] != "srgb" || len(c["components"].([]any)) != 3 || !strings.HasPrefix(c["hex"].(string), "#") {
							t.Errorf("%s: %s is not a valid colour: %v", f.Path, path, c)
						}
					}
					return
				}
				for k, child := range n {
					if m, ok := child.(map[string]any); ok {
						walk(path+"."+k, m)
					}
				}
			}
			walk("", v)
			if count < 20 {
				t.Errorf("%s %s: only %d tokens", th.Language.ID, f.Path, count)
			}
		}
	}
}

// Every role must reach the SwiftUI file, in light and dark.
func TestSwiftUIHasEveryRole(t *testing.T) {
	th := themes(t)[0]
	src := SwiftUI(th)[0].Content
	for i, r := range th.Light.Roles {
		want := "static let " + r.Name + " = Color(light: " + swiftHex(r.Color) + ", dark: " + swiftHex(th.Dark.Roles[i].Color)
		if !strings.Contains(src, want) {
			t.Errorf("missing %q", want)
		}
	}
}

// The Swift files are type-checked against the iOS SDK when Xcode is
// installed. Set SAILYARD_SWIFT=1 to run it; it takes a few seconds.
func TestSwiftUICompiles(t *testing.T) {
	if os.Getenv("SAILYARD_SWIFT") == "" {
		t.Skip("set SAILYARD_SWIFT=1 to type-check the Swift output")
	}
	if _, err := exec.LookPath("xcrun"); err != nil {
		t.Skip("no Xcode")
	}
	for _, th := range themes(t) {
		dir := t.TempDir()
		write(t, dir, SwiftUI(th))
		write(t, dir, []File{{"Theme/Usage.swift", swiftUsage}})
		files, _ := filepath.Glob(filepath.Join(dir, "Theme", "*.swift"))
		args := append([]string{"--sdk", "iphonesimulator", "swiftc", "-typecheck", "-swift-version", "6", "-target", "arm64-apple-ios17.0-simulator"}, files...)
		out, err := exec.Command("xcrun", args...).CombinedOutput()
		if err != nil {
			t.Fatalf("%s: swiftc failed:\n%s", th.Language.ID, out)
		}
	}
}

// swiftUsage uses everything the theme offers, the way an app would.
const swiftUsage = `import SwiftUI

struct UsageView: View {
    var body: some View {
        TabView {
            ScrollView {
                VStack(alignment: .leading, spacing: AppSpace.s4) {
                    Text("Title").appFont(.display).foregroundStyle(AppColor.text)
                    Text("Body").font(AppFont.body).foregroundStyle(AppColor.textMuted)
                    ForEach(AppText.allCases, id: \.self) { style in
                        Text("Sample").appFont(style)
                    }
                    Button("Continue") {}.buttonStyle(.appPrimary)
                    Button("Cancel") {}.buttonStyle(.appSecondary)
                    Button("Learn more") {}.buttonStyle(.appGhost)
                    Button("Delete", role: .destructive) {}.buttonStyle(.appDestructive)
                    Image(icon: .settings).fontWeight(AppIcon.weight)
                    Label("Delete", icon: .delete)
                    ForEach(AppIcon.allCases, id: \.self) { Image(icon: $0) }
                    Button("Wide") {}.buttonStyle(AppButtonStyle(kind: .primary, fullWidth: true)).disabled(true)
                    Text("Card").appCard()
                    Rectangle().fill(AppColor.scrim).frame(height: AppSize.control)
                    RoundedRectangle(cornerRadius: AppRadius.md).fill(AppColor.successSubtle)
                }
                .padding(AppSpace.s4)
            }
            .tabItem { Label("Home", systemImage: "house") }
        }
        .appChrome()
    }
}
`

// The React Native files are type-checked with tsc when
// SAILYARD_NODE_MODULES points at a node_modules folder that has
// typescript, react-native and @types/react in it.
func TestReactNativeTypeChecks(t *testing.T) {
	nm := os.Getenv("SAILYARD_NODE_MODULES")
	if nm == "" {
		t.Skip("set SAILYARD_NODE_MODULES to type-check the React Native output")
	}
	for _, th := range themes(t) {
		dir := t.TempDir()
		write(t, dir, ReactNative(th))
		write(t, dir, []File{{"Usage.tsx", tsUsage}, {"tsconfig.json", `{
  "compilerOptions": {
    "strict": true, "noEmit": true, "jsx": "react-jsx", "target": "esnext",
    "module": "esnext", "moduleResolution": "bundler", "skipLibCheck": true,
    "lib": ["esnext"], "types": [], "baseUrl": ".",
    "paths": { "*": ["` + nm + `/@types/*", "` + nm + `/*"] }
  },
  "include": ["**/*.ts", "**/*.tsx"]
}`}})
		cmd := exec.Command("node", filepath.Join(nm, "typescript", "bin", "tsc"), "-p", dir)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: tsc failed:\n%s", th.Language.ID, out)
		}
	}
}

const tsUsage = `import { useState } from 'react';
import { Text, View } from 'react-native';

import { Button } from './components/Button';
import { TabBar } from './components/TabBar';
import { useTheme } from './theme';

export function Usage() {
  const { colors, space, text, radius } = useTheme();
  const [tab, setTab] = useState('home');
  return (
    <View style={{ flex: 1, backgroundColor: colors.background, padding: space[4], borderRadius: radius.lg }}>
      <Text style={[text.display, { color: colors.text }]}>Title</Text>
      <Text style={[text.body, { color: colors.textMuted }]}>Body</Text>
      <Button title="Continue" onPress={() => {}} fullWidth />
      <Button title="Cancel" variant="secondary" />
      <Button title="Learn more" variant="ghost" />
      <Button title="Delete" variant="destructive" loading />
      <TabBar
        active={tab}
        onChange={setTab}
        bottomInset={20}
        tabs={[
          { key: 'home', label: 'Home', icon: ({ color, size }) => <View style={{ width: size, height: size, backgroundColor: color }} /> },
          { key: 'inbox', label: 'Inbox', badge: 3, icon: () => null },
        ]}
      />
    </View>
  );
}
`
