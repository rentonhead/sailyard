// Package detect reads a mobile app project without building or running it:
// which framework it uses, its app IDs, the permissions it asks for and the
// SDKs it depends on.
package detect

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Frameworks Sailyard supports, as written in sailyard.yaml.
const (
	ReactNative = "react-native"
	Flutter     = "flutter"
	SwiftUI     = "swiftui"
	Compose     = "compose"
)

// Project is what detection found. Paths are relative to Root and use
// forward slashes.
type Project struct {
	Root      string   `json:"root"`
	Framework string   `json:"framework"`
	Expo      bool     `json:"expo,omitempty"`
	Name      string   `json:"name,omitempty"`
	IOS       *IOS     `json:"ios,omitempty"`
	Android   *Android `json:"android,omitempty"`
	SDKs      []SDK    `json:"sdks,omitempty"`
	Notes     []string `json:"notes,omitempty"`
}

// IOS describes the iOS side of a project.
type IOS struct {
	BundleID string `json:"bundle_id,omitempty"`
	// Keys holds Info.plist entries, merged from Info.plist files, Xcode's
	// INFOPLIST_KEY_* build settings or Expo's app config.
	Keys map[string]Value `json:"keys,omitempty"`
	// Generated is true when the native project is created at build time
	// (Expo without a committed ios folder), so Keys come from app config.
	Generated bool `json:"generated,omitempty"`
	// PrivacyManifest is the path of the app's PrivacyInfo.xcprivacy, if any.
	PrivacyManifest string `json:"privacy_manifest,omitempty"`
	// PrivacyManifestInConfig is true when Expo's ios.privacyManifests is set.
	PrivacyManifestInConfig bool `json:"privacy_manifest_in_config,omitempty"`
	// Sources lists the files the keys were read from.
	Sources []string `json:"sources,omitempty"`
	// Unread lists files that should hold keys but couldn't be read, so a
	// missing key may not really be missing.
	Unread []string `json:"unread,omitempty"`
}

// Value is a configuration value and where it was found.
type Value struct {
	Value string `json:"value"`
	File  string `json:"file"`
	Line  int    `json:"line,omitempty"`
}

// Android describes the Android side of a project.
type Android struct {
	ApplicationID string    `json:"application_id,omitempty"`
	Permissions   []Located `json:"permissions,omitempty"`
	TargetSDK     int       `json:"target_sdk,omitempty"`
	TargetSDKAt   *Value    `json:"target_sdk_at,omitempty"`
	// TargetSDKNote explains why TargetSDK is unknown.
	TargetSDKNote string `json:"target_sdk_note,omitempty"`
	// Merged is true when permissions come from a merged manifest in the
	// build output, which includes the ones libraries add.
	Merged    bool     `json:"merged,omitempty"`
	Generated bool     `json:"generated,omitempty"`
	Sources   []string `json:"sources,omitempty"`
	Unread    []string `json:"unread,omitempty"`
}

// Located is a named item and where it was found.
type Located struct {
	Name string `json:"name"`
	File string `json:"file"`
	Line int    `json:"line,omitempty"`
}

// SDK is a dependency that matched the SDK catalog.
type SDK struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Provider string `json:"provider,omitempty"`
	Package  string `json:"package"`
	File     string `json:"file"`
}

// HasKey reports whether the Info.plist has the key.
func (i *IOS) HasKey(key string) bool {
	_, ok := i.Keys[key]
	return ok
}

// HasPermission reports whether the Android side asks for the permission.
func (a *Android) HasPermission(name string) (Located, bool) {
	for _, p := range a.Permissions {
		if p.Name == name {
			return p, true
		}
	}
	return Located{}, false
}

// Detect reads the project at root.
func Detect(root string) (*Project, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(abs); err != nil {
		return nil, err
	}
	p := &Project{Root: abs}
	pkg := readPackageJSON(abs)
	switch {
	case pkg != nil && (pkg.has("react-native") || pkg.has("expo")):
		detectReactNative(p, pkg)
	case isFlutter(abs):
		detectFlutter(p)
	case findXcodeProject(abs, false) != "":
		detectSwiftUI(p)
	case exists(filepath.Join(abs, "settings.gradle.kts")) || exists(filepath.Join(abs, "settings.gradle")):
		detectCompose(p)
	}
	sort.Slice(p.SDKs, func(i, j int) bool { return p.SDKs[i].ID < p.SDKs[j].ID })
	return p, nil
}

func (p *Project) rel(path string) string {
	r, err := filepath.Rel(p.Root, path)
	if err != nil {
		return filepath.ToSlash(path)
	}
	return filepath.ToSlash(r)
}

func (p *Project) note(s string) { p.Notes = append(p.Notes, s) }

func (p *Project) addSDKs(ecosystem string, packages []string, file string) {
	seen := map[string]bool{}
	for _, s := range p.SDKs {
		seen[s.ID] = true
	}
	for _, pkg := range packages {
		e := lookupSDK(ecosystem, pkg)
		if e == nil || seen[e.ID] {
			continue
		}
		seen[e.ID] = true
		p.SDKs = append(p.SDKs, SDK{
			ID: e.ID, Name: e.Name, Category: e.Category, Provider: e.Provider,
			Package: pkg, File: p.rel(file),
		})
	}
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func firstExisting(paths ...string) string {
	for _, p := range paths {
		if exists(p) {
			return p
		}
	}
	return ""
}

// lineOf returns the 1-based line of the first occurrence of needle, or 0.
func lineOf(data []byte, needle string) int {
	i := strings.Index(string(data), needle)
	if i < 0 {
		return 0
	}
	return strings.Count(string(data[:i]), "\n") + 1
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// FindProjects looks for app projects in the folders below root, up to two
// levels down. It's for monorepos, where the app isn't at the top.
func FindProjects(root string) []string {
	var found []string
	var walk func(dir string, depth int)
	walk = func(dir string, depth int) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		for _, e := range entries {
			name := e.Name()
			if !e.IsDir() || skipDirs[name] || strings.HasPrefix(name, ".") || strings.HasSuffix(name, ".xcodeproj") {
				continue
			}
			sub := filepath.Join(dir, name)
			if p, err := Detect(sub); err == nil && p.Framework != "" {
				found = append(found, sub)
				continue
			}
			if depth < 2 {
				walk(sub, depth+1)
			}
		}
	}
	walk(root, 1)
	return found
}
