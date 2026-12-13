package detect

import (
	"bytes"
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const androidNS = "http://schemas.android.com/apk/res/android"
const toolsNS = "http://schemas.android.com/tools"

type androidManifest struct {
	permissions []Located
	targetSDK   int
	targetLine  int
}

func parseAndroidManifest(data []byte, file string) (*androidManifest, error) {
	d := xml.NewDecoder(bytes.NewReader(data))
	d.Strict = false
	m := &androidManifest{}
	for {
		tok, err := d.Token()
		if err == io.EOF {
			return m, nil
		}
		if err != nil {
			return nil, err
		}
		t, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		line, _ := d.InputPos()
		switch t.Name.Local {
		case "uses-permission", "uses-permission-sdk-23":
			name, removed := "", false
			for _, a := range t.Attr {
				switch {
				case a.Name.Local == "name" && a.Name.Space == androidNS:
					name = a.Value
				case a.Name.Local == "node" && a.Name.Space == toolsNS && a.Value == "remove":
					removed = true
				}
			}
			if name != "" && !removed {
				m.permissions = append(m.permissions, Located{name, file, line})
			}
		case "uses-sdk":
			for _, a := range t.Attr {
				if a.Name.Local == "targetSdkVersion" && a.Name.Space == androidNS {
					if n, err := strconv.Atoi(a.Value); err == nil {
						m.targetSDK, m.targetLine = n, line
					}
				}
			}
		}
	}
}

// findMergedManifest returns the merged AndroidManifest.xml from a previous
// build, preferring the release variant. Its location has moved between
// Android Gradle Plugin versions, so a few layouts are tried.
func findMergedManifest(moduleDir string) string {
	base := filepath.Join(moduleDir, "build", "intermediates")
	var found []string
	for _, pattern := range []string{
		filepath.Join(base, "merged_manifest", "*", "*", "AndroidManifest.xml"),
		filepath.Join(base, "merged_manifest", "*", "AndroidManifest.xml"),
		filepath.Join(base, "merged_manifests", "*", "AndroidManifest.xml"),
		filepath.Join(base, "merged_manifests", "*", "*", "AndroidManifest.xml"),
	} {
		m, _ := filepath.Glob(pattern)
		found = append(found, m...)
	}
	if len(found) == 0 {
		return ""
	}
	sort.Strings(found)
	for _, f := range found {
		if strings.Contains(strings.ToLower(f), "release") {
			return f
		}
	}
	return found[0]
}

// readAndroidModule reads an Android application module: its Gradle file,
// its manifest, and the merged manifest if a build has run.
func readAndroidModule(p *Project, moduleDir, rootDir string) *Android {
	a := &Android{}
	gradle := firstExisting(filepath.Join(moduleDir, "build.gradle.kts"), filepath.Join(moduleDir, "build.gradle"))
	var gradleData []byte
	if gradle != "" {
		gradleData, _ = os.ReadFile(gradle)
		a.ApplicationID = gradleString(gradleData, "applicationId")
		if a.ApplicationID == "" {
			a.ApplicationID = gradleString(gradleData, "namespace")
		}
		a.Sources = append(a.Sources, p.rel(gradle))
		resolveTargetSDK(p, a, gradle, gradleData, rootDir)
	}

	source := filepath.Join(moduleDir, "src", "main", "AndroidManifest.xml")
	if m := readManifestFile(p, source); m != nil {
		a.Sources = append(a.Sources, p.rel(source))
		a.Permissions = m.permissions
	} else {
		a.Unread = append(a.Unread, p.rel(source))
	}

	// A merged manifest from an earlier build also has the permissions that
	// libraries add. It may be out of date, so the project's own files win
	// where both have an answer.
	merged := findMergedManifest(moduleDir)
	if merged == "" {
		p.note("Read " + p.rel(source) + " only. Libraries can add Android permissions of their own; after a build, Sailyard also reads the merged manifest.")
		return a
	}
	m := readManifestFile(p, merged)
	if m == nil {
		return a
	}
	a.Merged = true
	a.Sources = append(a.Sources, p.rel(merged))
	for _, perm := range m.permissions {
		if _, ok := a.HasPermission(perm.Name); !ok {
			a.Permissions = append(a.Permissions, perm)
		}
	}
	if a.TargetSDK == 0 && m.targetSDK > 0 {
		a.TargetSDK, a.TargetSDKNote = m.targetSDK, ""
		a.TargetSDKAt = &Value{strconv.Itoa(m.targetSDK), p.rel(merged), m.targetLine}
	}
	p.note("Also read " + p.rel(merged) + " from an earlier build. If you've changed dependencies since, build again.")
	return a
}

func readManifestFile(p *Project, path string) *androidManifest {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	m, err := parseAndroidManifest(data, p.rel(path))
	if err != nil {
		p.note("Couldn't read " + p.rel(path) + ": " + err.Error())
		return nil
	}
	return m
}

var gradleTarget = regexp.MustCompile(`(?m)^[ \t]*targetSdk(?:Version)?\b[ \t]*(?:=|[ \t])[ \t]*(.+?)[ \t]*$`)

// resolveTargetSDK finds targetSdk in a Gradle file. It follows the two
// indirections that templates commonly use: an ext property in the root
// build file, and a version catalog entry.
func resolveTargetSDK(p *Project, a *Android, gradle string, data []byte, rootDir string) {
	m := gradleTarget.FindSubmatchIndex(data)
	if m == nil {
		a.TargetSDKNote = "targetSdk isn't set in " + p.rel(gradle) + "."
		return
	}
	expr := strings.Trim(strings.TrimSpace(string(data[m[2]:m[3]])), "() ")
	line := bytes.Count(data[:m[2]], []byte("\n")) + 1
	set := func(n int, file string, line int) {
		a.TargetSDK = n
		a.TargetSDKAt = &Value{strconv.Itoa(n), p.rel(file), line}
	}
	if n, err := strconv.Atoi(expr); err == nil {
		set(n, gradle, line)
		return
	}
	switch {
	case strings.Contains(expr, "flutter.targetSdkVersion"):
		a.TargetSDKNote = "targetSdk comes from the Flutter SDK (flutter.targetSdkVersion), so it depends on your Flutter version."
	case strings.Contains(expr, "rootProject"):
		name := expr[strings.LastIndex(expr, ".")+1:]
		for _, f := range []string{"build.gradle", "build.gradle.kts"} {
			path := filepath.Join(rootDir, f)
			root, err := os.ReadFile(path)
			if err != nil {
				continue
			}
			re := regexp.MustCompile(`(?m)^\s*(?:set\(\s*")?` + regexp.QuoteMeta(name) + `"?\s*(?:=|,)\s*(\d+)`)
			if mm := re.FindSubmatchIndex(root); mm != nil {
				n, _ := strconv.Atoi(string(root[mm[2]:mm[3]]))
				set(n, path, bytes.Count(root[:mm[2]], []byte("\n"))+1)
				return
			}
		}
		a.TargetSDKNote = "targetSdk refers to " + expr + ", which Sailyard couldn't resolve."
	case strings.Contains(expr, "libs.versions."):
		alias := strings.TrimPrefix(expr[strings.Index(expr, "libs.versions."):], "libs.versions.")
		alias = strings.SplitN(alias, ".get", 2)[0]
		toml := filepath.Join(rootDir, "gradle", "libs.versions.toml")
		if v, line, ok := tomlVersion(toml, alias); ok {
			if n, err := strconv.Atoi(v); err == nil {
				set(n, toml, line)
				return
			}
		}
		a.TargetSDKNote = "targetSdk refers to " + expr + ", which Sailyard couldn't resolve."
	default:
		a.TargetSDKNote = "targetSdk is set to " + expr + ", which Sailyard couldn't resolve."
	}
}

func gradleString(data []byte, name string) string {
	re := regexp.MustCompile(`(?m)^\s*` + name + `\s*(?:=|\s)\s*["']([^"']+)["']`)
	if m := re.FindSubmatch(data); m != nil {
		return string(m[1])
	}
	return ""
}

// catalogKey normalises a version catalog alias. Gradle treats '-', '_'
// and '.' in aliases as the same separator.
func catalogKey(s string) string {
	return strings.NewReplacer("-", ".", "_", ".").Replace(strings.TrimSpace(s))
}

// readToml reads the [versions] and [libraries] tables of a Gradle version
// catalog. It handles the common one-line forms, not all of TOML.
func readToml(path string) (versions map[string]plistEntry, libraries map[string]string) {
	versions, libraries = map[string]plistEntry{}, map[string]string{}
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	section := ""
	for i, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") {
			section = strings.Trim(line, "[] ")
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key, value = catalogKey(key), strings.TrimSpace(value)
		switch section {
		case "versions":
			versions[key] = plistEntry{strings.Trim(value, `"'`), i + 1}
		case "libraries":
			if strings.HasPrefix(value, `"`) {
				parts := strings.Split(strings.Trim(value, `"`), ":")
				if len(parts) >= 2 {
					libraries[key] = parts[0] + ":" + parts[1]
				}
				continue
			}
			if mod := tomlField(value, "module"); mod != "" {
				libraries[key] = mod
			} else if g, n := tomlField(value, "group"), tomlField(value, "name"); g != "" && n != "" {
				libraries[key] = g + ":" + n
			}
		}
	}
	return
}

func tomlField(inline, field string) string {
	re := regexp.MustCompile(`\b` + field + `\s*=\s*"([^"]+)"`)
	if m := re.FindStringSubmatch(inline); m != nil {
		return m[1]
	}
	return ""
}

func tomlVersion(path, alias string) (string, int, bool) {
	versions, _ := readToml(path)
	e, ok := versions[catalogKey(alias)]
	return e.value, e.line, ok
}

var gradleCoordinate = regexp.MustCompile(`["']([\w.\-]+):([\w.\-]+)(?::[^"']*)?["']`)
var gradleCatalogRef = regexp.MustCompile(`\blibs\.([\w.]+)`)

// gradleDependencies lists group:artifact coordinates used in a Gradle
// build file, resolving version catalog references.
func gradleDependencies(data []byte, catalog map[string]string) []string {
	var deps []string
	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if !(strings.HasPrefix(trimmed, "implementation") || strings.HasPrefix(trimmed, "api") ||
			strings.Contains(trimmed, "Implementation(") || strings.Contains(trimmed, "Implementation ")) {
			continue
		}
		for _, m := range gradleCoordinate.FindAllStringSubmatch(trimmed, -1) {
			deps = appendUnique(deps, m[1]+":"+m[2])
		}
		for _, m := range gradleCatalogRef.FindAllStringSubmatch(trimmed, -1) {
			if mod, ok := catalog[catalogKey(m[1])]; ok {
				deps = appendUnique(deps, mod)
			}
		}
	}
	return deps
}

// findAndroidAppModule returns the directory of the Gradle module that
// builds the app: app/ by convention, otherwise the first module that
// applies the Android application plugin.
func findAndroidAppModule(root string) string {
	if firstExisting(filepath.Join(root, "app", "build.gradle.kts"), filepath.Join(root, "app", "build.gradle")) != "" {
		return filepath.Join(root, "app")
	}
	entries, _ := os.ReadDir(root)
	for _, e := range entries {
		if !e.IsDir() || skipDirs[e.Name()] || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		dir := filepath.Join(root, e.Name())
		f := firstExisting(filepath.Join(dir, "build.gradle.kts"), filepath.Join(dir, "build.gradle"))
		if f == "" {
			continue
		}
		data, _ := os.ReadFile(f)
		if bytes.Contains(data, []byte("com.android.application")) || bytes.Contains(data, []byte("android.application")) {
			return dir
		}
	}
	return ""
}

var settingsName = regexp.MustCompile(`rootProject\.name\s*=\s*["']([^"']+)["']`)

func detectCompose(p *Project) {
	p.Framework = Compose
	if data, err := os.ReadFile(firstExisting(filepath.Join(p.Root, "settings.gradle.kts"), filepath.Join(p.Root, "settings.gradle"))); err == nil {
		if m := settingsName.FindSubmatch(data); m != nil {
			p.Name = string(m[1])
		}
	}
	module := findAndroidAppModule(p.Root)
	if module == "" {
		p.note("Found Gradle settings but no Android application module.")
		return
	}
	p.Android = readAndroidModule(p, module, p.Root)

	gradle := firstExisting(filepath.Join(module, "build.gradle.kts"), filepath.Join(module, "build.gradle"))
	data, _ := os.ReadFile(gradle)
	_, catalog := readToml(filepath.Join(p.Root, "gradle", "libs.versions.toml"))
	p.addSDKs("maven", gradleDependencies(data, catalog), gradle)
	if !bytes.Contains(data, []byte("compose")) {
		p.note("This looks like a native Android app without Jetpack Compose. The store checks still apply.")
	}
}
