package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/rentonhead/sailyard/internal/check"
	"github.com/rentonhead/sailyard/internal/detect"
	"github.com/rentonhead/sailyard/internal/manifest"
	"github.com/rentonhead/sailyard/internal/ui/emit"
	"github.com/rentonhead/sailyard/internal/ui/theme"
)

const uiUsage = `Usage: sailyard ui <command> [path] [options]

Commands:
  languages   list the design languages
  init        write the theme and starter components for the project's framework
  preview     print an HTML page that shows the design languages

The design language and accent colour come from the ui: block of
sailyard.yaml, or from --language and --accent.
`

func runUI(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, uiUsage)
		return 2
	}
	switch args[0] {
	case "languages":
		return runUILanguages(stdout, stderr)
	case "init":
		return runUIInit(args[1:], stdout, stderr)
	case "preview":
		return runUIPreview(args[1:], stdout, stderr)
	case "help", "-h", "-help", "--help":
		fmt.Fprint(stdout, uiUsage)
		return 0
	}
	fmt.Fprintf(stderr, "sailyard ui: unknown command %q\n\n%s", args[0], uiUsage)
	return 2
}

func runUILanguages(stdout, stderr io.Writer) int {
	all, err := theme.Languages()
	if err != nil {
		fmt.Fprintf(stderr, "sailyard: %v\n", err)
		return 2
	}
	for _, l := range all {
		fmt.Fprintf(stdout, "%-10s %s  %s\n", l.ID, l.Accent, l.Summary)
		fonts := l.Fonts.Heading
		if l.Fonts.Body != l.Fonts.Heading {
			fonts += " + " + l.Fonts.Body
		}
		fmt.Fprintf(stdout, "%-10s fonts: %s\n\n", "", fonts)
	}
	fmt.Fprintln(stdout, "Pick one in sailyard.yaml:\n\n  ui:\n    language: friendly\n    accent: \"#cf432c\"   # optional: your brand colour")
	return 0
}

// pickTheme builds the theme from the flags, then sailyard.yaml, then the
// default language.
func pickTheme(root, language, accent string, stderr io.Writer) (theme.Theme, bool) {
	if language == "" || accent == "" {
		doc, err := manifest.Load(filepath.Join(root, manifest.FileName))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			fmt.Fprintf(stderr, "sailyard: %v\nFix %s, or pass --language and --accent.\n", err, manifest.FileName)
			return theme.Theme{}, false
		}
		if err == nil && doc.Manifest.UI != nil {
			if language == "" {
				language = doc.Manifest.UI.Language
			}
			if accent == "" && (language == doc.Manifest.UI.Language) {
				accent = doc.Manifest.UI.Accent
			}
		}
	}
	if language == "" {
		language = "neutral"
	}
	l, err := theme.Find(language)
	if err != nil {
		fmt.Fprintf(stderr, "sailyard: %v\n", err)
		return theme.Theme{}, false
	}
	t, err := theme.Build(l, accent)
	if err != nil {
		fmt.Fprintf(stderr, "sailyard: %v\n", err)
		return theme.Theme{}, false
	}
	return t, true
}

func runUIPreview(args []string, stdout, stderr io.Writer) int {
	flags := newFlags("ui preview", "Print an HTML page with every design language, or one with --language.\nSave it and open it in a browser: sailyard ui preview > preview.html", stderr)
	language := flags.String("language", "", "show only this design language")
	accent := flags.String("accent", "", "use this accent colour, such as #cf432c")
	dir, err := parseArgs(flags, args)
	if err != nil {
		return argsExit(err)
	}
	var themes []theme.Theme
	if *language == "" && *accent == "" {
		all, err := theme.Languages()
		if err != nil {
			fmt.Fprintf(stderr, "sailyard: %v\n", err)
			return 2
		}
		for _, l := range all {
			t, err := theme.Build(l, "")
			if err != nil {
				fmt.Fprintf(stderr, "sailyard: %v\n", err)
				return 2
			}
			themes = append(themes, t)
		}
	} else {
		t, ok := pickTheme(dir, *language, *accent, stderr)
		if !ok {
			return 2
		}
		themes = append(themes, t)
	}
	fmt.Fprint(stdout, emit.Preview(themes))
	return 0
}

// placement says where each group of generated files goes in a project.
type placement struct {
	code   string // folder for framework code, relative to the root
	pkg    string // Kotlin package, for Compose
	notes  []string
	tokens string
}

var (
	namespaceRe = regexp.MustCompile(`(?m)^\s*namespace\s*=?\s*["']([\w.]+)["']`)
	swiftMainRe = regexp.MustCompile(`@main\s+struct\s+\w+\s*:\s*App\b`)
)

func place(p *detect.Project, dir string) (placement, error) {
	pl := placement{tokens: "ui/tokens"}
	root := p.Root
	exists := func(rel string) bool { _, err := os.Stat(filepath.Join(root, rel)); return err == nil }
	switch p.Framework {
	case detect.ReactNative:
		pl.code = "."
		if exists("src") {
			pl.code = "src"
		}
	case detect.Flutter:
		pl.code = "."
	case detect.SwiftUI:
		app := findSwiftAppFolder(root)
		if app == "" {
			return pl, errors.New("couldn't find the SwiftUI app's source folder (the one with the @main App); pass it with --dir")
		}
		pl.code = app
		if !xcodeSyncsFolders(root) {
			pl.notes = append(pl.notes, "In Xcode, add the Theme folder to the app target (File > Add Files).")
		}
	case detect.Compose:
		module := "app"
		for _, f := range []string{"app/build.gradle.kts", "app/build.gradle"} {
			if data, err := os.ReadFile(filepath.Join(root, f)); err == nil {
				if m := namespaceRe.FindSubmatch(data); m != nil {
					pl.pkg = string(m[1]) + ".ui.theme"
				}
			}
		}
		if pl.pkg == "" && p.Android != nil && p.Android.ApplicationID != "" {
			pl.pkg = p.Android.ApplicationID + ".ui.theme"
		}
		if pl.pkg == "" {
			return pl, errors.New("couldn't read the app's namespace from app/build.gradle(.kts); pass the folder with --dir and check the package line")
		}
		src := module + "/src/main/java"
		if exists(module + "/src/main/kotlin") {
			src = module + "/src/main/kotlin"
		}
		pl.code = src + "/" + strings.ReplaceAll(pl.pkg, ".", "/")
	default:
		return pl, fmt.Errorf("the UI kit doesn't support %q projects", p.Framework)
	}
	if dir != "" {
		pl.code = filepath.ToSlash(filepath.Clean(dir))
	}
	return pl, nil
}

// findSwiftAppFolder returns the folder, relative to root, of the Swift
// file that declares the @main App.
func findSwiftAppFolder(root string) string {
	var found string
	skip := map[string]bool{"Pods": true, "build": true, ".build": true, "DerivedData": true, "node_modules": true, ".git": true}
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || found != "" {
			return filepath.SkipDir
		}
		rel, _ := filepath.Rel(root, path)
		if d.IsDir() {
			if skip[d.Name()] || strings.HasSuffix(d.Name(), "Tests") || strings.Count(rel, string(filepath.Separator)) > 3 {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".swift") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err == nil && swiftMainRe.Match(data) {
			found = filepath.ToSlash(filepath.Dir(rel))
		}
		return nil
	})
	return found
}

// xcodeSyncsFolders reports whether the Xcode project picks up new files
// in its folders by itself (Xcode 16 and later).
func xcodeSyncsFolders(root string) bool {
	matches, _ := filepath.Glob(filepath.Join(root, "*.xcodeproj", "project.pbxproj"))
	for _, m := range matches {
		if data, err := os.ReadFile(m); err == nil && strings.Contains(string(data), "PBXFileSystemSynchronizedRootGroup") {
			return true
		}
	}
	return false
}

func runUIInit(args []string, stdout, stderr io.Writer) int {
	flags := newFlags("ui init", "Write the theme and starter components (buttons, tab bar, and icons where the\nplatform has them built in) for the project's framework, plus design tokens\nin ui/tokens. Existing files are never overwritten.", stderr)
	language := flags.String("language", "", "design language (default: ui.language in sailyard.yaml, or neutral)")
	accent := flags.String("accent", "", "accent colour, such as #cf432c (default: ui.accent, or the language's own)")
	dryRun := flags.Bool("dry-run", false, "list the files without writing them")
	dir := flags.String("dir", "", "folder for the code files, relative to the project")
	path, err := parseArgs(flags, args)
	if err != nil {
		return argsExit(err)
	}
	p, ok := detectProject(path, stderr)
	if !ok {
		return 2
	}
	t, ok := pickTheme(p.Root, *language, *accent, stderr)
	if !ok {
		return 2
	}
	pl, err := place(p, *dir)
	if err != nil {
		fmt.Fprintf(stderr, "sailyard: %v\n", err)
		return 2
	}

	var files []emit.File
	join := func(base string, fs []emit.File) {
		for _, f := range fs {
			files = append(files, emit.File{Path: filepath.ToSlash(filepath.Join(base, f.Path)), Content: f.Content})
		}
	}
	switch p.Framework {
	case detect.ReactNative:
		join(pl.code, emit.ReactNative(t))
	case detect.Flutter:
		join(pl.code, emit.Flutter(t))
	case detect.SwiftUI:
		join(pl.code, emit.SwiftUI(t))
	case detect.Compose:
		join(pl.code, emit.Compose(t, pl.pkg))
	}
	for _, f := range emit.DTCG(t) {
		files = append(files, emit.File{Path: "ui/" + f.Path, Content: f.Content})
	}

	var clash []string
	for _, f := range files {
		if _, err := os.Stat(filepath.Join(p.Root, f.Path)); err == nil {
			clash = append(clash, f.Path)
		}
	}
	if len(clash) > 0 {
		fmt.Fprintf(stderr, "sailyard: these files already exist, and ui init never overwrites anything:\n")
		for _, c := range clash {
			fmt.Fprintf(stderr, "  %s\n", c)
		}
		fmt.Fprintf(stderr, "\nMove them aside, or put the code in another folder with --dir. Nothing was written.\n")
		return 1
	}

	verb := "Wrote"
	if *dryRun {
		verb = "Would write"
	} else {
		for _, f := range files {
			full := filepath.Join(p.Root, f.Path)
			if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
				fmt.Fprintf(stderr, "sailyard: %v\n", err)
				return 2
			}
			out, err := os.OpenFile(full, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
			if err == nil {
				_, err = out.WriteString(f.Content)
				if cerr := out.Close(); err == nil {
					err = cerr
				}
			}
			if err != nil {
				fmt.Fprintf(stderr, "sailyard: %v\n", err)
				return 2
			}
		}
	}
	fmt.Fprintf(stdout, "%s the %s theme (accent %s) for %s:\n", verb, t.Language.Name, t.Accent.Hex(), check.FrameworkName(p.Framework, p.Expo))
	for _, f := range files {
		fmt.Fprintf(stdout, "  %s\n", f.Path)
	}
	fmt.Fprintln(stdout)
	for _, line := range nextSteps(p.Framework, t) {
		fmt.Fprintln(stdout, line)
	}
	for _, n := range pl.notes {
		fmt.Fprintln(stdout, n)
	}
	return 0
}

func nextSteps(framework string, t theme.Theme) []string {
	f := t.Language.Fonts
	fonts := f.Heading
	if f.Body != f.Heading {
		fonts += " and " + f.Body
	}
	common := fmt.Sprintf("Text uses the system font until %s are added to the app; then turn on brandFonts in the theme file.", fonts)
	if framework == detect.ReactNative || framework == detect.Compose {
		common = fmt.Sprintf("Text uses the system font until %s are added to the app; then set the font families in the theme file.", fonts)
	}
	switch framework {
	case detect.ReactNative:
		return []string{"Use it: const { colors, space, text } = useTheme(); <Button title=\"Save\" />; <Button title=\"Later\" variant=\"ghost\" />; <TextField label=\"Email\" />; <TabBar tabs={…} />.", common}
	case detect.Flutter:
		return []string{"Use it: MaterialApp(theme: AppTheme.light, darkTheme: AppTheme.dark, …); AppButton(label: 'Save', onPressed: …); AppTextField(label: 'Email'); AppColors.of(context); Icon(AppIcons.settings).", common}
	case detect.SwiftUI:
		return []string{"Use it: Button(\"Save\") {}.buttonStyle(.appPrimary); .buttonStyle(.appTonal); AppTextField(\"Email\", text: $email); AppColor.text; Image(icon: .settings); .appChrome() on the root view.", common}
	case detect.Compose:
		return []string{"Use it: wrap the app in AppTheme { … }; AppButton(\"Save\", onClick = {}); AppTextField(email, { email = it }, label = \"Email\"); AppTabBar(…); AppTheme.colors.text.", common}
	}
	return nil
}
