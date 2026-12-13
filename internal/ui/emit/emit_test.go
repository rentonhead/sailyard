package emit

import (
	"encoding/json"
	"flag"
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
    @State private var email = ""
    @State private var password = ""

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
                    Button("Cancel") {}.buttonStyle(.appOutline)
                    Button("Add", systemImage: AppIcon.add.rawValue) {}.buttonStyle(.appTonal)
                    Button("Small") {}.buttonStyle(AppButtonStyle(.tonal, size: .small))
                    Button("Large") {}.buttonStyle(AppButtonStyle(.primary, size: .large, fullWidth: true))
                    Button("Learn more") {}.buttonStyle(.appGhost)
                    Button("Delete", role: .destructive) {}.buttonStyle(.appDestructive)
                    Image(icon: .settings).fontWeight(AppIcon.weight)
                    Label("Delete", icon: .delete)
                    ForEach(AppIcon.allCases, id: \.self) { Image(icon: $0) }
                    Button("Wide") {}.buttonStyle(AppButtonStyle(.primary, fullWidth: true)).disabled(true)
                    Text("Card").appCard()
                    AppTextField("Email", text: $email, prompt: "name@example.com", message: "We never share it.")
                    AppTextField("Password", text: $password, secure: true, error: "Too short")
                    VStack(spacing: 0) {
                        AppListRow("Notifications", icon: .notifications, value: "On", chevron: true)
                        AppListRow("Account", subtitle: "Signed in")
                    }
                    .appCard()
                    HStack {
                        AppTag("New", tone: .accent)
                        AppTag("Paid", tone: .success)
                        AppTag("Late", tone: .danger)
                        AppTag("Draft")
                    }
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
import { Card } from './components/Card';
import { ListRow } from './components/ListRow';
import { TabBar } from './components/TabBar';
import { Tag } from './components/Tag';
import { TextField } from './components/TextField';
import { look, useReduceMotion, useTheme } from './theme';

export function Usage() {
  const { colors, space, text, radius } = useTheme();
  const [tab, setTab] = useState('home');
  const [email, setEmail] = useState('');
  const reduceMotion = useReduceMotion();
  const square = ({ color, size }: { color: string; size: number }) => (
    <View style={{ width: size, height: size, backgroundColor: color }} />
  );
  return (
    <View style={{ flex: 1, backgroundColor: colors.background, padding: space[4], borderRadius: radius.lg }}>
      <Text style={[text.display, { color: colors.text }]}>Title</Text>
      <Text style={[text.body, { color: colors.textMuted }]}>Body</Text>
      <Button title="Continue" onPress={() => {}} fullWidth />
      <Button title="Cancel" variant="outline" size="small" />
      <Button title="Add" variant="tonal" icon={square} size="large" />
      <Text>{look.primaryButton + String(reduceMotion)}</Text>
      <TextField label="Email" value={email} onChangeText={setEmail} keyboardType="email-address" message="We never share it." />
      <TextField label="Password" secureTextEntry error="Too short" onFocus={() => {}} />
      <Card padding={space[3]} style={{ marginTop: space[4] }}>
        <ListRow title="Notifications" value="On" chevron onPress={() => {}} icon={square} />
        <ListRow title="Account" subtitle="Signed in" />
      </Card>
      <Tag label="Paid" tone="success" />
      <Tag label="Draft" />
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

var composeRoles = []string{"primary", "onPrimary", "primaryContainer", "onPrimaryContainer", "inversePrimary", "secondary", "onSecondary", "secondaryContainer", "onSecondaryContainer", "tertiary", "onTertiary", "tertiaryContainer", "onTertiaryContainer", "background", "onBackground", "surface", "onSurface", "surfaceVariant", "onSurfaceVariant", "surfaceTint", "inverseSurface", "inverseOnSurface", "error", "onError", "errorContainer", "onErrorContainer", "outline", "outlineVariant", "scrim", "surfaceBright", "surfaceContainer", "surfaceContainerHigh", "surfaceContainerHighest", "surfaceContainerLow", "surfaceContainerLowest", "surfaceDim", "primaryFixed", "primaryFixedDim", "onPrimaryFixed", "onPrimaryFixedVariant", "secondaryFixed", "secondaryFixedDim", "onSecondaryFixed", "onSecondaryFixedVariant", "tertiaryFixed", "tertiaryFixedDim", "onTertiaryFixed", "onTertiaryFixedVariant"}

// block returns the text from the line starting with start up to the
// first line that is exactly end.
func block(t *testing.T, src, start, end string) string {
	t.Helper()
	i := strings.Index(src, start)
	if i < 0 {
		t.Fatalf("no %q", start)
	}
	j := strings.Index(src[i:], end)
	if j < 0 {
		t.Fatalf("%q isn't closed", start)
	}
	return src[i : i+j]
}

func countArg(b, name string) int {
	return strings.Count(b, "\n    "+name+": ") + strings.Count(b, "\n    "+name+" = ")
}

func TestComposeColorScheme(t *testing.T) {
	for _, th := range themes(t) {
		src := Compose(th, "com.example.app.ui.theme")[0].Content
		for _, mode := range []string{"Light", "Dark"} {
			b := block(t, src, "private val "+mode+"Scheme = ", "\n)\n")
			for _, r := range composeRoles {
				if n := countArg(b, r); n != 1 {
					t.Errorf("%s %s scheme sets %s %d times", th.Language.ID, mode, r, n)
				}
			}
			if n := strings.Count(b, "= Color("); n != len(composeRoles) {
				t.Errorf("%s %s scheme has %d colours, want %d", th.Language.ID, mode, n, len(composeRoles))
			}
			app := block(t, src, "val "+mode+"AppColors = AppColors(", "\n)\n")
			for _, r := range th.Light.Roles {
				if countArg(app, r.Name) != 1 {
					t.Errorf("%s %sAppColors is missing %s", th.Language.ID, mode, r.Name)
				}
			}
		}
	}
}

func TestFlutterColorScheme(t *testing.T) {
	var want []string
	for _, r := range composeRoles {
		switch r {
		case "background", "onBackground", "surfaceVariant": // deprecated in Flutter
		case "inverseOnSurface":
			want = append(want, "onInverseSurface")
		default:
			want = append(want, r)
		}
	}
	want = append(want, "shadow")
	for _, th := range themes(t) {
		src := Flutter(th)[0].Content
		for _, mode := range []string{"light", "dark"} {
			b := block(t, src, "  static const _"+mode+"Scheme = ColorScheme(", "\n  );\n")
			for _, r := range want {
				if n := strings.Count(b, "\n    "+r+": "); n != 1 {
					t.Errorf("%s %s scheme sets %s %d times", th.Language.ID, mode, r, n)
				}
			}
			if n := strings.Count(b, ": Color("); n != len(want) {
				t.Errorf("%s %s scheme has %d colours, want %d", th.Language.ID, mode, n, len(want))
			}
			app := block(t, src, "  static const "+mode+" = AppColors(", "\n  );\n")
			for _, r := range th.Light.Roles {
				if strings.Count(app, "\n    "+r.Name+": ") != 1 {
					t.Errorf("%s AppColors.%s is missing %s", th.Language.ID, mode, r.Name)
				}
			}
		}
		if n := strings.Count(src, "TextStyle(fontFamily:"); n != 15 {
			t.Errorf("%s: %d text styles, want 15", th.Language.ID, n)
		}
	}
}

// Every generated file: no formatting mistakes, and brackets that pair up.
func TestGeneratedFilesWellFormed(t *testing.T) {
	for _, th := range themes(t) {
		var all []File
		all = append(all, SwiftUI(th)...)
		all = append(all, ReactNative(th)...)
		all = append(all, Flutter(th)...)
		all = append(all, Compose(th, "com.example.app.ui.theme")...)
		all = append(all, DTCG(th)...)
		for _, f := range all {
			if strings.Contains(f.Content, "%!") || strings.Contains(f.Content, "<nil>") {
				t.Errorf("%s %s has a formatting mistake", th.Language.ID, f.Path)
			}
			for _, pair := range []string{"()", "[]", "{}"} {
				if o, c := strings.Count(f.Content, pair[:1]), strings.Count(f.Content, pair[1:]); o != c {
					t.Errorf("%s %s: %d %q but %d %q", th.Language.ID, f.Path, o, pair[:1], c, pair[1:])
				}
			}
		}
	}
}

var update = flag.Bool("update", false, "rewrite the golden files")

// The output for one language is kept in testdata/golden, so a change to
// a template shows up as a diff in review. Run with -update to accept it.
func TestGolden(t *testing.T) {
	type file struct{ dir, path, content, body string }
	gen := func(id string) []file {
		l, _ := theme.Find(id)
		th, _ := theme.Build(l, "")
		var all []file
		for _, set := range []struct {
			dir     string
			comment string
			files   []File
		}{
			{"swiftui", "//", SwiftUI(th)},
			{"reactnative", "//", ReactNative(th)},
			{"flutter", "//", Flutter(th)},
			{"compose", "//", Compose(th, "com.example.app.ui.theme")},
			{"tokens", "", DTCG(th)},
		} {
			for _, f := range set.files {
				body := f.Content
				if set.comment != "" {
					body = strings.TrimPrefix(body, header(th, set.comment))
				}
				all = append(all, file{set.dir, f.Path, f.Content, body})
			}
		}
		return all
	}
	// Neutral pins every file. Friendly (pill buttons, a raised primary,
	// a rounded fallback font) pins only the files whose code differs
	// from neutral's, which are the ones the design language changes.
	// Each framework has its own folder: RN's theme/ and SwiftUI's Theme/
	// would collide on a case-insensitive disk.
	neutral := gen("neutral")
	same := map[string]string{}
	for _, f := range neutral {
		same[f.dir+"/"+f.path] = f.body
	}
	var friendly []file
	for _, f := range gen("friendly") {
		if same[f.dir+"/"+f.path] != f.body {
			friendly = append(friendly, f)
		}
	}
	for _, set := range []struct {
		id    string
		files []file
	}{{"neutral", neutral}, {"friendly", friendly}} {
		for _, f := range set.files {
			path := filepath.Join("testdata", "golden", set.id, f.dir, filepath.FromSlash(f.path))
			if *update {
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(f.content), 0o644); err != nil {
					t.Fatal(err)
				}
				continue
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Errorf("%s %s: %v (run go test -update)", set.id, f.path, err)
				continue
			}
			if string(want) != f.content {
				t.Errorf("%s %s differs from the golden file; run go test ./internal/ui/emit -update and review the diff", set.id, f.path)
			}
		}
	}
}
