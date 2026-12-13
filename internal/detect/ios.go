package detect

import (
	"bufio"
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// plistEntry is a top-level Info.plist value. Arrays and dictionaries are
// skipped: nothing Sailyard checks so far needs them.
type plistEntry struct {
	value string
	line  int
}

var errBinaryPlist = errors.New("binary property lists aren't supported")

func parsePlist(data []byte) (map[string]plistEntry, error) {
	if bytes.HasPrefix(data, []byte("bplist")) {
		return nil, errBinaryPlist
	}
	d := xml.NewDecoder(bytes.NewReader(data))
	d.Strict = false
	out := map[string]plistEntry{}
	depth := 0 // 1 = <plist>, 2 = top-level <dict>
	key, keyLine := "", 0
	for {
		tok, err := d.Token()
		if err == io.EOF {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			depth++
			if depth != 3 {
				continue
			}
			line, _ := d.InputPos()
			name := t.Name.Local
			switch name {
			case "key":
				var s string
				if err := d.DecodeElement(&s, &t); err != nil {
					return nil, err
				}
				depth--
				key, keyLine = strings.TrimSpace(s), line
			case "string", "integer", "real", "date":
				var s string
				if err := d.DecodeElement(&s, &t); err != nil {
					return nil, err
				}
				depth--
				if key != "" {
					out[key] = plistEntry{s, keyLine}
				}
				key = ""
			case "true", "false":
				if key != "" {
					out[key] = plistEntry{name, keyLine}
				}
				key = ""
			default: // array, dict, data
				if err := d.Skip(); err != nil {
					return nil, err
				}
				depth--
				if key != "" {
					out[key] = plistEntry{"", keyLine}
				}
				key = ""
			}
		case xml.EndElement:
			depth--
		}
	}
}

// pbxproj holds what Sailyard reads from an Xcode project.pbxproj file.
type pbxproj struct {
	bundleIDs      []string
	infoKeys       map[string]plistEntry // INFOPLIST_KEY_* build settings, without the prefix
	infoPlistFiles []string
	spmProducts    []string
}

var pbxSetting = regexp.MustCompile(`^\s*([A-Za-z_][A-Za-z0-9_]*)\s*=\s*(.*?);\s*$`)
var pbxSection = regexp.MustCompile(`^/\* (Begin|End) (\w+) section \*/`)

func parsePbxproj(data []byte) *pbxproj {
	px := &pbxproj{infoKeys: map[string]plistEntry{}}
	section := ""
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	line := 0
	for sc.Scan() {
		line++
		text := sc.Text()
		if m := pbxSection.FindStringSubmatch(text); m != nil {
			if m[1] == "Begin" {
				section = m[2]
			} else {
				section = ""
			}
			continue
		}
		m := pbxSetting.FindStringSubmatch(text)
		if m == nil {
			continue
		}
		name, value := m[1], unquotePbx(m[2])
		switch {
		case name == "PRODUCT_BUNDLE_IDENTIFIER":
			px.bundleIDs = appendUnique(px.bundleIDs, value)
		case name == "INFOPLIST_FILE":
			px.infoPlistFiles = appendUnique(px.infoPlistFiles, value)
		case strings.HasPrefix(name, "INFOPLIST_KEY_"):
			key := strings.TrimPrefix(name, "INFOPLIST_KEY_")
			if _, seen := px.infoKeys[key]; !seen {
				px.infoKeys[key] = plistEntry{value, line}
			}
		case name == "productName" && section == "XCSwiftPackageProductDependency":
			px.spmProducts = appendUnique(px.spmProducts, value)
		}
	}
	return px
}

func unquotePbx(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		s = s[1 : len(s)-1]
		s = strings.NewReplacer(`\"`, `"`, `\\`, `\`, `\n`, "\n", `\t`, "\t").Replace(s)
	}
	return s
}

func appendUnique(list []string, v string) []string {
	for _, x := range list {
		if x == v {
			return list
		}
	}
	return append(list, v)
}

func isTestTarget(s string) bool {
	return strings.Contains(s, "Tests") || strings.Contains(s, "UITests")
}

// appBundleID picks the app target's bundle ID out of all the ones in the
// project, skipping test targets and unresolved build variables.
func (px *pbxproj) appBundleID() string {
	for _, id := range px.bundleIDs {
		if !isTestTarget(id) && !strings.Contains(id, "$(") {
			return id
		}
	}
	for _, id := range px.bundleIDs {
		if !isTestTarget(id) {
			return id
		}
	}
	return ""
}

// findXcodeProject looks for an .xcodeproj in dir, or one level below it
// unless shallow is set. Pods.xcodeproj is CocoaPods' and never the app's.
func findXcodeProject(dir string, shallow bool) string {
	match := func(pattern string) string {
		found, _ := filepath.Glob(pattern)
		for _, f := range found {
			if filepath.Base(f) != "Pods.xcodeproj" && exists(filepath.Join(f, "project.pbxproj")) {
				return f
			}
		}
		return ""
	}
	if f := match(filepath.Join(dir, "*.xcodeproj")); f != "" || shallow {
		return f
	}
	return match(filepath.Join(dir, "*", "*.xcodeproj"))
}

// readXcodeProject reads the iOS side of a project from its .xcodeproj.
// It returns the parsed pbxproj too, so callers can pick up SPM products.
func readXcodeProject(p *Project, xcodeproj string) (*IOS, *pbxproj) {
	ios := &IOS{Keys: map[string]Value{}}
	pbxPath := filepath.Join(xcodeproj, "project.pbxproj")
	data, err := os.ReadFile(pbxPath)
	if err != nil {
		p.note("Couldn't read " + p.rel(pbxPath) + ": " + err.Error())
		return ios, &pbxproj{infoKeys: map[string]plistEntry{}}
	}
	px := parsePbxproj(data)
	ios.BundleID = px.appBundleID()

	projectDir := filepath.Dir(xcodeproj)
	for _, f := range px.infoPlistFiles {
		if isTestTarget(f) {
			continue
		}
		for _, v := range []string{"$(SRCROOT)/", "${SRCROOT}/", "$(PROJECT_DIR)/", "${PROJECT_DIR}/"} {
			f = strings.TrimPrefix(f, v)
		}
		if strings.Contains(f, "$(") || strings.Contains(f, "${") {
			ios.Unread = append(ios.Unread, f)
			p.note("INFOPLIST_FILE is " + f + ", which uses a build variable Sailyard can't resolve.")
			continue
		}
		path := filepath.Join(projectDir, filepath.FromSlash(f))
		if !readPlistInto(p, ios, path) {
			ios.Unread = append(ios.Unread, p.rel(path))
		}
	}
	if len(px.infoKeys) > 0 {
		rel := p.rel(pbxPath)
		for k, e := range px.infoKeys {
			if _, ok := ios.Keys[k]; !ok {
				ios.Keys[k] = Value{e.value, rel, e.line}
			}
		}
		ios.Sources = append(ios.Sources, rel)
	}
	ios.PrivacyManifest = findPrivacyManifest(p, projectDir)
	return ios, px
}

func readPlistInto(p *Project, ios *IOS, path string) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		p.note("Couldn't read " + p.rel(path) + ".")
		return false
	}
	entries, err := parsePlist(data)
	if err != nil {
		p.note("Couldn't read " + p.rel(path) + ": " + err.Error())
		return false
	}
	rel := p.rel(path)
	for k, e := range entries {
		ios.Keys[k] = Value{e.value, rel, e.line}
	}
	ios.Sources = append(ios.Sources, rel)
	return true
}

var skipDirs = map[string]bool{
	"Pods": true, "build": true, "DerivedData": true, ".build": true,
	"node_modules": true, ".git": true, "Carthage": true, ".symlinks": true,
}

// findPrivacyManifest looks for the app's own PrivacyInfo.xcprivacy. SDKs in
// Pods carry their own, and those don't count for the app.
func findPrivacyManifest(p *Project, dir string) string {
	found := ""
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			name := d.Name()
			depth := strings.Count(strings.TrimPrefix(path, dir), string(filepath.Separator))
			if path != dir && (skipDirs[name] || strings.HasSuffix(name, ".xcassets") || depth > 4) {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Name() == "PrivacyInfo.xcprivacy" {
			found = p.rel(path)
			return filepath.SkipAll
		}
		return nil
	})
	return found
}

// podfileDependencies returns the direct dependencies listed in Podfile.lock.
func podfileDependencies(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var deps []string
	in := false
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "DEPENDENCIES:") {
			in = true
			continue
		}
		if !in {
			continue
		}
		if !strings.HasPrefix(line, "  - ") {
			break
		}
		name := strings.TrimPrefix(line, "  - ")
		name = strings.Trim(strings.Fields(name)[0], `"`)
		deps = append(deps, name)
	}
	return deps
}

func detectSwiftUI(p *Project) {
	p.Framework = SwiftUI
	xcodeproj := findXcodeProject(p.Root, false)
	p.Name = strings.TrimSuffix(filepath.Base(xcodeproj), ".xcodeproj")
	ios, px := readXcodeProject(p, xcodeproj)
	p.IOS = ios
	if v, ok := ios.Keys["CFBundleDisplayName"]; ok && v.Value != "" && !strings.Contains(v.Value, "$(") {
		p.Name = v.Value
	}
	p.addSDKs("spm", px.spmProducts, filepath.Join(xcodeproj, "project.pbxproj"))
	lock := filepath.Join(filepath.Dir(xcodeproj), "Podfile.lock")
	p.addSDKs("pods", podfileDependencies(lock), lock)
}
