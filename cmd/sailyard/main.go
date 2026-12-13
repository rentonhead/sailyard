// Command sailyard checks a mobile app project against App Store and Google
// Play requirements, using the facts recorded in sailyard.yaml.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"time"

	"github.com/rentonhead/sailyard/internal/check"
	"github.com/rentonhead/sailyard/internal/detect"
	"github.com/rentonhead/sailyard/internal/manifest"
)

// version is set at release time with -ldflags "-X main.version=...".
var version = "dev"

const usage = `Sailyard checks a mobile app project before it goes to the App Store
or Google Play.

Usage:
  sailyard <command> [path] [options]

Commands:
  init      detect the project and draft sailyard.yaml
  check     run the App Store and Google Play checks
  doctor    show what Sailyard found in the project, and which tools are installed
  ui        design languages, themes, buttons, tab bars and icons (sailyard ui -h)
  version   print the version

The path defaults to the current directory.
Run "sailyard <command> -h" for a command's options.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "init":
		return runInit(args[1:], stdout, stderr)
	case "check":
		return runCheck(args[1:], stdout, stderr)
	case "ui":
		return runUI(args[1:], stdout, stderr)
	case "doctor":
		return runDoctor(args[1:], stdout, stderr)
	case "version", "-version", "--version":
		fmt.Fprintln(stdout, "sailyard", versionString())
		return 0
	case "help", "-h", "-help", "--help":
		fmt.Fprint(stdout, usage)
		return 0
	}
	fmt.Fprintf(stderr, "sailyard: unknown command %q\n\n%s", args[0], usage)
	return 2
}

func versionString() string {
	if version != "dev" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return version
}

// errUsage means the command line was wrong and the problem has already
// been printed.
var errUsage = errors.New("usage")

// parseArgs parses flags that may come before or after the path argument.
// It prints its own errors; flag.ErrHelp means -h was given.
func parseArgs(flags *flag.FlagSet, args []string) (string, error) {
	var positional []string
	for {
		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return "", err
			}
			return "", errUsage
		}
		if flags.NArg() == 0 {
			break
		}
		positional = append(positional, flags.Arg(0))
		args = flags.Args()[1:]
	}
	switch len(positional) {
	case 0:
		return ".", nil
	case 1:
		return positional[0], nil
	}
	fmt.Fprintf(flags.Output(), "sailyard %s: expected one path, got %d: %s\n", flags.Name(), len(positional), strings.Join(positional, " "))
	return "", errUsage
}

// argsExit is the exit code for a parseArgs error: 0 for -h, 2 otherwise.
func argsExit(err error) int {
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	return 2
}

func newFlags(name, summary string, stderr io.Writer) *flag.FlagSet {
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {
		fmt.Fprintf(stderr, "Usage: sailyard %s [path] [options]\n\n%s\n", name, summary)
		if hasFlags(flags) {
			fmt.Fprintln(stderr, "\nOptions:")
			flags.PrintDefaults()
		}
	}
	return flags
}

func hasFlags(flags *flag.FlagSet) bool {
	n := 0
	flags.VisitAll(func(*flag.Flag) { n++ })
	return n > 0
}

func detectProject(dir string, stderr io.Writer) (*detect.Project, bool) {
	p, err := detect.Detect(dir)
	if err != nil {
		fmt.Fprintf(stderr, "sailyard: %v\n", err)
		return nil, false
	}
	if p.Framework == "" {
		fmt.Fprintf(stderr, "sailyard: no React Native, Flutter, SwiftUI or Jetpack Compose project found in %s\n", p.Root)
		if found := detect.FindProjects(p.Root); len(found) > 0 {
			fmt.Fprintln(stderr, "\nThese folders below it look like apps. Run Sailyard on one of them:")
			for _, f := range found {
				rel, err := filepath.Rel(p.Root, f)
				if err != nil {
					rel = f
				}
				fmt.Fprintf(stderr, "  %s\n", filepath.ToSlash(rel))
			}
		}
		return nil, false
	}
	return p, true
}

func runInit(args []string, stdout, stderr io.Writer) int {
	flags := newFlags("init", "Detects the project and writes a first sailyard.yaml. It never overwrites an existing one.", stderr)
	print := flags.Bool("print", false, "print the draft instead of writing sailyard.yaml")
	dir, err := parseArgs(flags, args)
	if err != nil {
		return argsExit(err)
	}
	p, ok := detectProject(dir, stderr)
	if !ok {
		return 2
	}
	draft := manifest.Draft(p)
	if *print {
		stdout.Write(draft)
		return 0
	}
	path := filepath.Join(p.Root, manifest.FileName)
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, fs.ErrExist) {
		fmt.Fprintf(stderr, "sailyard: %s already exists, and init never overwrites it. Run `sailyard init --print` to see a fresh draft.\n", manifest.FileName)
		return 2
	}
	if err != nil {
		fmt.Fprintf(stderr, "sailyard: %v\n", err)
		return 2
	}
	if _, err := f.Write(draft); err != nil {
		f.Close()
		fmt.Fprintf(stderr, "sailyard: %v\n", err)
		return 2
	}
	if err := f.Close(); err != nil {
		fmt.Fprintf(stderr, "sailyard: %v\n", err)
		return 2
	}
	fmt.Fprintf(stdout, "Wrote %s for a %s project (%s, %s).\n", manifest.FileName,
		check.FrameworkName(p.Framework, p.Expo), count(len(draftPermissionNames(p)), "permission"), count(len(p.SDKs), "known SDK"))
	fmt.Fprintln(stdout, "Fill in the empty fields, then run `sailyard check`.")
	return 0
}

func draftPermissionNames(p *detect.Project) map[string]bool {
	names := map[string]bool{}
	if p.IOS != nil {
		for k := range p.IOS.Keys {
			if n := detect.PermissionForIOSKey(k); n != "" {
				names[n] = true
			}
		}
	}
	if p.Android != nil {
		for _, perm := range p.Android.Permissions {
			if n := detect.PermissionForAndroid(perm.Name); n != "" {
				names[n] = true
			}
		}
	}
	return names
}

func count(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return fmt.Sprintf("%d %ss", n, word)
}

func runCheck(args []string, stdout, stderr io.Writer) int {
	flags := newFlags("check", "Runs the App Store and Google Play checks. Exits with 1 when there are errors.", stderr)
	format := flags.String("format", "text", "output format: text, json or sarif")
	list := flags.Bool("rules", false, "list the rules, their sources and when each source was last checked")
	dir, err := parseArgs(flags, args)
	if err != nil {
		return argsExit(err)
	}
	if *format != "text" && *format != "json" && *format != "sarif" {
		fmt.Fprintf(stderr, "sailyard: unknown format %q (use text, json or sarif)\n", *format)
		return 2
	}
	all, err := check.Rules()
	if err != nil {
		fmt.Fprintf(stderr, "sailyard: %v\n", err)
		return 2
	}
	if *list {
		check.WriteRuleList(stdout, all, time.Now())
		return 0
	}
	p, ok := detectProject(dir, stderr)
	if !ok {
		return 2
	}
	doc, err := manifest.Load(filepath.Join(p.Root, manifest.FileName))
	if errors.Is(err, fs.ErrNotExist) {
		fmt.Fprintf(stderr, "sailyard: no %s in %s. Run `sailyard init` to draft one.\n", manifest.FileName, p.Root)
		return 2
	}
	if err != nil {
		fmt.Fprintf(stderr, "sailyard: %v\n", err)
		return 2
	}
	doc.Path = manifest.FileName
	rep := check.Run(&check.Context{Project: p, Manifest: doc, ManifestFile: manifest.FileName}, all)
	switch *format {
	case "json":
		err = check.WriteJSON(stdout, rep)
	case "sarif":
		err = check.WriteSARIF(stdout, rep, all, versionString())
	default:
		check.WriteText(stdout, rep, p.Expo, useColor(stdout))
	}
	if err != nil {
		fmt.Fprintf(stderr, "sailyard: %v\n", err)
		return 2
	}
	if rep.Count(check.Error) > 0 {
		return 1
	}
	return 0
}

func useColor(w io.Writer) bool {
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return false
	}
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func runDoctor(args []string, stdout, stderr io.Writer) int {
	flags := newFlags("doctor", "Shows what Sailyard found in the project, and which build tools are installed.", stderr)
	dir, err := parseArgs(flags, args)
	if err != nil {
		return argsExit(err)
	}
	p, err := detect.Detect(dir)
	if err != nil {
		fmt.Fprintf(stderr, "sailyard: %v\n", err)
		return 2
	}
	row := func(label, format string, a ...any) {
		fmt.Fprintf(stdout, "%-12s %s\n", label, fmt.Sprintf(format, a...))
	}
	row("Project", "%s", p.Root)
	row("Framework", "%s", check.FrameworkName(p.Framework, p.Expo))
	if p.Name != "" {
		row("Name", "%s", p.Name)
	}
	if p.IOS != nil {
		from := strings.Join(p.IOS.Sources, ", ")
		row("iOS", "%s (from %s)", orDash(p.IOS.BundleID), orDash(from))
		pm := p.IOS.PrivacyManifest
		if pm == "" && p.IOS.PrivacyManifestInConfig {
			pm = "in app.json"
		}
		row("", "privacy manifest: %s", orDash(pm))
	}
	if p.Android != nil {
		row("Android", "%s (from %s)", orDash(p.Android.ApplicationID), orDash(strings.Join(p.Android.Sources, ", ")))
		if p.Android.TargetSDK > 0 {
			row("", "targetSdk %d", p.Android.TargetSDK)
		} else {
			row("", "targetSdk unknown")
		}
	}
	names := draftPermissionNames(p)
	var perms []string
	for _, s := range detect.Permissions() {
		if names[s.Name] {
			perms = append(perms, s.Name)
		}
	}
	row("Permissions", "%s", orDash(strings.Join(perms, ", ")))
	var sdks []string
	for _, s := range p.SDKs {
		sdks = append(sdks, s.ID)
	}
	row("SDKs", "%s", orDash(strings.Join(sdks, ", ")))
	if _, err := os.Stat(filepath.Join(p.Root, manifest.FileName)); err == nil {
		row("Manifest", "%s", manifest.FileName)
	} else {
		row("Manifest", "none yet (run `sailyard init`)")
	}

	fmt.Fprintln(stdout)
	for _, tool := range toolsFor(p.Framework) {
		state := "not found"
		if path, err := exec.LookPath(tool); err == nil {
			state = path
		}
		row(tool, "%s", state)
	}
	for _, n := range p.Notes {
		fmt.Fprintf(stdout, "\nnote: %s", n)
	}
	if len(p.Notes) > 0 {
		fmt.Fprintln(stdout)
	}
	return 0
}

func toolsFor(framework string) []string {
	var tools []string
	switch framework {
	case detect.ReactNative:
		tools = []string{"node", "npx"}
	case detect.Flutter:
		tools = []string{"flutter"}
	}
	if runtime.GOOS == "darwin" && framework != detect.Compose {
		tools = append(tools, "xcodebuild")
	}
	if framework != detect.SwiftUI {
		tools = append(tools, "java")
	}
	return append(tools, "git")
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
