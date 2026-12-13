package check

import (
	"sort"
	"strings"

	"github.com/rentonhead/sailyard/internal/detect"
)

func init() {
	register("apple.account-deletion", appleAccountDeletion)
	register("apple.privacy-policy-link", applePrivacyPolicyLink)
	register("apple.purpose-strings", applePurposeStrings)
	register("apple.privacy-manifest", applePrivacyManifest)
	register("apple.tracking-transparency", appleTracking)
	register("apple.export-compliance-key", appleExportCompliance)
}

// unsure softens a "key is missing" finding when Sailyard couldn't read one
// of the files the key could be in.
func unsure(c *Context, f Finding) Finding {
	if unread := c.Project.IOS.Unread; len(unread) > 0 {
		f.Severity = Warning
		f.Message += " Sailyard couldn't read " + strings.Join(unread, ", ") + ", so it may be there."
	}
	return f
}

// plistWhere describes where Info.plist keys go for this project.
func plistWhere(c *Context) string {
	ios := c.Project.IOS
	switch {
	case ios.Generated:
		return "app.json"
	case len(ios.Sources) > 0:
		return strings.Join(ios.Sources, " and ")
	}
	return "Info.plist"
}

func plistHowTo(c *Context) string {
	if c.Project.IOS.Generated {
		return " In app.json, put it under expo.ios.infoPlist, or set it through the config plugin's permission option."
	}
	return ""
}

func appleAccountDeletion(c *Context, r *Rule) []Finding {
	m := c.Manifest
	if !m.HasSignIn() || m.Accounts.Deletion == "in_app" {
		return nil
	}
	if m.Accounts.Deletion == "" {
		return []Finding{c.inManifest([]string{"accounts", "deletion"},
			"People can sign in (accounts.sign_in: %s), but accounts.deletion isn't set.", strings.Join(m.Accounts.SignIn, ", "))}
	}
	return []Finding{c.inManifest([]string{"accounts", "deletion"},
		"People can sign in, but accounts.deletion is %q. Apple requires deletion inside the app.", m.Accounts.Deletion)}
}

func applePrivacyPolicyLink(c *Context, r *Rule) []Finding {
	url := c.Manifest.App.Links.PrivacyPolicy
	if url == "" {
		return []Finding{c.inManifest([]string{"app", "links", "privacy_policy"}, "app.links.privacy_policy is empty.")}
	}
	return nil
}

func applePurposeStrings(c *Context, r *Rule) []Finding {
	ios := c.Project.IOS
	var out []Finding
	for _, name := range sortedPermissionNames(c) {
		spec := detect.PermissionByName(name)
		if spec == nil || len(spec.IOSKeys) == 0 || !c.Manifest.Permissions[name].On("ios") {
			continue
		}
		found := false
		for _, k := range spec.IOSKeys {
			found = found || ios.HasKey(k)
		}
		if found {
			continue
		}
		f := c.inManifest([]string{"permissions", name},
			"sailyard.yaml lists the %s permission, but %s has no %s.", name, plistWhere(c), spec.IOSKeys[0])
		f.Fix = "Add " + spec.IOSKeys[0] + " with the reason from sailyard.yaml." + plistHowTo(c)
		if ios.Generated {
			// A config plugin may add the key at build time with its default text.
			f.Severity = Warning
			f.Message += " A config plugin may add it at build time, but its default text is generic. Set your own."
		}
		out = append(out, unsure(c, f))
	}
	for _, key := range sortedKeys(ios.Keys) {
		v := ios.Keys[key]
		if strings.HasSuffix(key, "UsageDescription") && strings.TrimSpace(v.Value) == "" {
			f := at(v.File, v.Line, "%s is empty. iOS shows this text when it asks for access, and an empty one gets the app rejected.", key)
			out = append(out, f)
		}
	}
	return out
}

func applePrivacyManifest(c *Context, r *Rule) []Finding {
	ios := c.Project.IOS
	if ios.PrivacyManifest != "" || ios.PrivacyManifestInConfig {
		return nil
	}
	switch {
	case ios.Generated:
		f := at("app.json", 0, "No privacy manifest is set in app.json. If the app's code, or a library without a privacy manifest of its own, uses required reason APIs, declare them in expo.ios.privacyManifests.")
		f.Severity = Info
		f.Fix = "Check which required reason APIs the app uses and declare them in expo.ios.privacyManifests in app.json."
		return []Finding{f}
	case c.Project.Framework == detect.Flutter:
		f := at("ios/Runner", 0, "The app target has no PrivacyInfo.xcprivacy. Plugins that include their own privacy manifest cover their own API use. Add one to the app if its own code, or a plugin without a manifest, uses required reason APIs.")
		f.Severity = Info
		return []Finding{f}
	}
	file := ""
	if len(ios.Sources) > 0 {
		file = ios.Sources[0]
	}
	return []Finding{at(file, 0, "The iOS project has no PrivacyInfo.xcprivacy. Almost every app uses at least one required reason API (UserDefaults, for example), and App Store Connect rejects uploads that don't declare them.")}
}

func appleTracking(c *Context, r *Rule) []Finding {
	if !c.Manifest.Tracking || c.Project.IOS.HasKey("NSUserTrackingUsageDescription") {
		return nil
	}
	f := c.inManifest([]string{"tracking"}, "sailyard.yaml says the app tracks people, but %s has no NSUserTrackingUsageDescription, so it can't ask for permission.", plistWhere(c))
	f.Fix = r.Fix + plistHowTo(c)
	return []Finding{unsure(c, f)}
}

func appleExportCompliance(c *Context, r *Rule) []Finding {
	if c.Project.IOS.HasKey("ITSAppUsesNonExemptEncryption") {
		return nil
	}
	ios := c.Project.IOS
	file := ""
	if len(ios.Sources) > 0 {
		file = ios.Sources[0]
	}
	f := at(file, 0, "ITSAppUsesNonExemptEncryption isn't set in %s.", plistWhere(c))
	if c.Project.IOS.Generated {
		f.File = "app.json"
		f.Fix = "Set expo.ios.config.usesNonExemptEncryption in app.json. Most apps that only use HTTPS and the system's encryption set it to false, but check Apple's page for your case."
	}
	return []Finding{f}
}

func sortedPermissionNames(c *Context) []string {
	names := make([]string, 0, len(c.Manifest.Permissions))
	for k := range c.Manifest.Permissions {
		names = append(names, k)
	}
	sort.Strings(names)
	return names
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
