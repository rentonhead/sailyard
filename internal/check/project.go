package check

import (
	"bytes"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/rentonhead/sailyard/internal/detect"
	sdkcatalog "github.com/rentonhead/sailyard/sdk-catalog"
)

func init() {
	register("manifest.schema", manifestSchema)
	register("manifest.permission-undeclared", permissionUndeclared)
	register("manifest.sdk-undeclared", sdkUndeclared)
	register("manifest.code-disagrees", codeDisagrees)
	register("secrets.tracked", secretsTracked)
	register("project.readable", projectReadable)
}

func projectReadable(c *Context, r *Rule) []Finding {
	p := c.Project
	if p.IOS == nil && p.Android == nil {
		f := at("", 0, "Sailyard couldn't read the app's iOS or Android configuration, so none of the App Store or Google Play checks ran.")
		if p.Expo {
			f.File = "app.json"
		}
		return []Finding{f}
	}
	var out []Finding
	if p.IOS != nil && len(p.IOS.Unread) > 0 {
		f := at(p.IOS.Unread[0], 0, "Couldn't read %s, so the iOS results may be incomplete.", strings.Join(p.IOS.Unread, ", "))
		f.Severity = Warning
		out = append(out, f)
	}
	if p.Android != nil && len(p.Android.Unread) > 0 {
		f := at(p.Android.Unread[0], 0, "Couldn't read %s, so the Android results may be incomplete.", strings.Join(p.Android.Unread, ", "))
		f.Severity = Warning
		out = append(out, f)
	}
	return out
}

func manifestSchema(c *Context, r *Rule) []Finding {
	var networks []string
	all, _ := sdkcatalog.All()
	for _, e := range all {
		if e.Category == "ads" {
			networks = append(networks, e.ID)
		}
	}
	var out []Finding
	for _, p := range c.Manifest.Validate(networks) {
		f := at(c.ManifestFile, p.Line, "%s", p.Message)
		if p.Warning {
			f.Severity = Warning
		}
		out = append(out, f)
	}
	return out
}

// nativePermission is a permission the native project asks for.
type nativePermission struct {
	name, native, file string
	line               int
}

func nativePermissions(p *detect.Project) []nativePermission {
	var out []nativePermission
	seen := map[string]bool{}
	if p.IOS != nil {
		for _, key := range sortedKeys(p.IOS.Keys) {
			if name := detect.PermissionForIOSKey(key); name != "" && !seen[name] {
				seen[name] = true
				v := p.IOS.Keys[key]
				out = append(out, nativePermission{name, key, v.File, v.Line})
			}
		}
	}
	if p.Android != nil {
		for _, perm := range p.Android.Permissions {
			if name := detect.PermissionForAndroid(perm.Name); name != "" && !seen[name] {
				seen[name] = true
				out = append(out, nativePermission{name, strings.TrimPrefix(perm.Name, "android.permission."), perm.File, perm.Line})
			}
		}
	}
	return out
}

func permissionUndeclared(c *Context, r *Rule) []Finding {
	var out []Finding
	m := c.Manifest
	for _, np := range nativePermissions(c.Project) {
		if _, ok := m.Permissions[np.name]; !ok {
			out = append(out, at(np.file, np.line, "The app asks for %s (%s), but sailyard.yaml has no permissions.%s.", np.name, np.native, np.name))
		}
	}
	for _, name := range sortedPermissionNames(c) {
		perm := m.Permissions[name]
		var missing []string
		for _, lang := range m.Languages() {
			if strings.TrimSpace(perm.Reason[lang]) == "" {
				missing = append(missing, lang)
			}
		}
		if len(missing) > 0 {
			out = append(out, c.inManifest([]string{"permissions", name},
				"permissions.%s has no reason in %s.", name, strings.Join(missing, ", ")))
		}
	}
	return out
}

func sdkUndeclared(c *Context, r *Rule) []Finding {
	m := c.Manifest
	var out []Finding
	for _, s := range c.Project.SDKs {
		var msg string
		switch s.Category {
		case "ads":
			if m.Ads == nil || !contains(m.Ads.Networks, s.ID) {
				msg = "%s, from %s, shows ads, but ads.networks doesn't list " + s.ID + "."
			}
		case "analytics", "crash_reporting", "attribution":
			if !m.Via(s.ID) {
				msg = "%s, from %s, collects data, but no data entry has via: " + s.ID + "."
			}
		case "sign_in":
			if !contains(m.Accounts.SignIn, s.Provider) {
				msg = "%s, from %s, signs people in, but accounts.sign_in doesn't list " + s.Provider + "."
			}
		case "payments":
			if !m.Payments.InAppPurchases && !m.Payments.Subscriptions {
				msg = "%s, from %s, takes payments, but payments.in_app_purchases and payments.subscriptions are both false."
			}
		}
		if msg != "" {
			out = append(out, at(s.File, 0, msg, s.Name, s.Package))
		}
	}
	return out
}

func codeDisagrees(c *Context, r *Rule) []Finding {
	m, p := c.Manifest, c.Project
	var out []Finding
	if m.App.Framework != "" && p.Framework != "" && m.App.Framework != p.Framework {
		f := c.inManifest([]string{"app", "framework"}, "sailyard.yaml says %s, but the project looks like %s.", FrameworkName(m.App.Framework, false), FrameworkName(p.Framework, p.Expo))
		f.Severity = Error
		out = append(out, f)
	}
	if p.IOS != nil && m.App.IDs.IOS != "" && p.IOS.BundleID != "" && m.App.IDs.IOS != p.IOS.BundleID {
		out = append(out, c.inManifest([]string{"app", "ids", "ios"}, "app.ids.ios is %s, but the project's bundle ID is %s.", m.App.IDs.IOS, p.IOS.BundleID))
	}
	if p.Android != nil && m.App.IDs.Android != "" && p.Android.ApplicationID != "" && m.App.IDs.Android != p.Android.ApplicationID {
		out = append(out, c.inManifest([]string{"app", "ids", "android"}, "app.ids.android is %s, but the project's application ID is %s.", m.App.IDs.Android, p.Android.ApplicationID))
	}
	if !m.Tracking {
		if p.IOS != nil && p.IOS.HasKey("NSUserTrackingUsageDescription") {
			v := p.IOS.Keys["NSUserTrackingUsageDescription"]
			out = append(out, at(v.File, v.Line, "The app asks for App Tracking Transparency permission, but sailyard.yaml says tracking: false."))
		}
		for _, s := range p.SDKs {
			if s.Category == "att" {
				out = append(out, at(s.File, 0, "%s is in the dependencies, so the app asks people for tracking permission, but sailyard.yaml says tracking: false.", s.Package))
			}
		}
	}
	return out
}

// secretsTracked looks for signing keys and credentials among the files
// git tracks. Android's shared debug keystore is fine to commit.
func secretsTracked(c *Context, r *Rule) []Finding {
	cmd := exec.Command("git", "-C", c.Project.Root, "ls-files", "-z")
	outb, err := cmd.Output()
	if err != nil {
		return nil // not a git repository, or no git
	}
	var out []Finding
	files := strings.Split(strings.TrimRight(string(outb), "\x00"), "\x00")
	sort.Strings(files)
	jsonRead := 0
	for _, f := range files {
		if f == "" {
			continue
		}
		base := path.Base(f)
		ext := strings.ToLower(path.Ext(base))
		switch {
		case base == "debug.keystore":
			continue
		case ext == ".p8" || ext == ".p12" || ext == ".jks" || ext == ".keystore" || ext == ".mobileprovision":
			out = append(out, at(f, 0, "%s is tracked by git. Signing keys and API keys shouldn't be in the repository.", f))
		case base == ".env" || (strings.HasPrefix(base, ".env.") && !isEnvTemplate(base)):
			f := at(f, 0, "%s is tracked by git. Environment files usually hold secrets.", f)
			f.Severity = Warning
			out = append(out, f)
		case ext == ".json" && jsonRead < 2000:
			jsonRead++
			if isServiceAccountKey(filepath.Join(c.Project.Root, filepath.FromSlash(f))) {
				out = append(out, at(f, 0, "%s is a Google service account key, and it's tracked by git.", f))
			}
		}
	}
	return out
}

func isEnvTemplate(name string) bool {
	for _, s := range []string{".example", ".sample", ".template", ".dist"} {
		if strings.HasSuffix(name, s) {
			return true
		}
	}
	return false
}

func isServiceAccountKey(path string) bool {
	info, err := os.Stat(path)
	if err != nil || info.Size() > 64*1024 {
		return false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	return bytes.Contains(data, []byte(`"private_key"`)) && bytes.Contains(data, []byte(`"service_account"`))
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}
