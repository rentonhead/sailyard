package manifest

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/rentonhead/sailyard/internal/detect"
	"go.yaml.in/yaml/v3"
)

// Draft writes a first sailyard.yaml from what detection found. Anything it
// can't know is left empty with a comment, so `sailyard check` points at it.
func Draft(p *detect.Project) []byte {
	var b strings.Builder
	w := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }

	w("# sailyard.yaml: the facts about this app, in one place. Sailyard's store\n")
	w("# checks read it, and so will its legal documents and store forms.\n")
	w("#\n")
	w("# `sailyard init` drafted this from the project files. Fill in what's empty,\n")
	w("# correct what's wrong, then run `sailyard check`.\n\n")

	w("app:\n")
	w("  name: %s\n", scalar(p.Name))
	w("  framework: %s\n", p.Framework)
	iosID, androidID := "", ""
	if p.IOS != nil {
		iosID = p.IOS.BundleID
	}
	if p.Android != nil {
		androidID = p.Android.ApplicationID
	}
	if iosID != "" || androidID != "" {
		w("  ids:\n")
		if iosID != "" {
			w("    ios: %s\n", scalar(iosID))
		}
		if androidID != "" {
			w("    android: %s\n", scalar(androidID))
		}
	}
	w("  publisher:\n")
	w("    name: \"\"             # as shown in the stores\n")
	w("    country: \"\"          # two-letter code, such as TR\n")
	w("    privacy_contact: \"\"  # an email address for privacy requests\n")
	w("  links:\n")
	w("    website: \"\"\n")
	w("    privacy_policy: \"\"   # both stores require one\n")
	w("    account_deletion: \"\" # if the app has accounts: a web page where people can ask for deletion\n")
	w("  markets: []           # where the app is sold, such as [TR, EU, US]\n")
	w("  languages: [en]\n\n")

	var signIn []string
	byCategory := map[string][]detect.SDK{}
	for _, s := range p.SDKs {
		byCategory[s.Category] = append(byCategory[s.Category], s)
		if s.Category == "sign_in" && s.Provider != "" {
			signIn = append(signIn, s.Provider)
		}
	}
	sort.Strings(signIn)
	w("accounts:\n")
	if len(signIn) > 0 {
		w("  sign_in: [%s]  # found from SDKs; add email or phone if the app offers them\n", strings.Join(signIn, ", "))
	} else {
		w("  sign_in: []  # such as [email, google, apple]; leave empty if the app has no accounts\n")
	}
	w("  deletion: \"\"  # in_app once people can delete their account inside the app\n\n")

	var collectors []detect.SDK
	for _, c := range []string{"analytics", "crash_reporting", "attribution"} {
		collectors = append(collectors, byCategory[c]...)
	}
	w("data: []\n")
	if len(collectors) > 0 {
		w("# These SDKs collect data. Add an entry for each kind of data they\n")
		w("# collect, with via: naming the SDK. For example:\n")
		w("#   - type: crash_data\n")
		w("#     purposes: [diagnostics]\n")
		w("#     via: %s\n", collectors[0].ID)
		w("# Found:")
		for _, s := range collectors {
			w(" %s (%s)", s.ID, s.Name)
			if s.ID != collectors[len(collectors)-1].ID {
				w(",")
			}
		}
		w("\n")
	}
	w("\n")

	perms := draftPermissions(p)
	if len(perms) == 0 {
		w("permissions: {}\n\n")
	} else {
		w("permissions:\n")
		for _, name := range sortedPermKeys(perms) {
			dp := perms[name]
			w("  %s:\n", name)
			if len(dp.platforms) == 1 && p.IOS != nil && p.Android != nil {
				w("    platforms: [%s]  # only the %s project asks for it\n", dp.platforms[0], dp.platforms[0])
			}
			w("    reason:\n")
			if dp.text != "" {
				w("      en: %s  # copied from the iOS project; move it if it isn't English\n", scalar(dp.text))
			} else {
				w("      en: \"\"\n")
			}
		}
		w("\n")
	}

	payments := len(byCategory["payments"]) > 0
	w("payments:\n")
	w("  in_app_purchases: %t\n", payments)
	w("  subscriptions: false\n\n")

	if ads := byCategory["ads"]; len(ads) > 0 {
		var ids []string
		for _, s := range ads {
			ids = append(ids, s.ID)
		}
		w("ads:\n")
		w("  networks: [%s]\n", strings.Join(ids, ", "))
		w("  personalized: false  # true if ads are targeted using personal data\n\n")
	}

	tracking := len(byCategory["att"]) > 0
	if p.IOS != nil && p.IOS.HasKey("NSUserTrackingUsageDescription") {
		tracking = true
	}
	w("# true if the app links its data with other companies' data for ads,\n")
	w("# or shares it with data brokers (Apple's definition of tracking)\n")
	w("tracking: %t\n", tracking)
	w("\n# The UI kit's look: a design language and, if you like, your brand colour.\n")
	w("# `sailyard ui languages` lists the languages; `sailyard ui init` writes the theme.\n")
	w("# ui:\n#   language: neutral\n#   accent: \"#2f6fe4\"\n")
	return []byte(b.String())
}

type draftPermission struct {
	text      string
	platforms []string
}

// draftPermissions collects the permissions the native project asks for,
// with the existing iOS usage description as the starting reason.
func draftPermissions(p *detect.Project) map[string]*draftPermission {
	out := map[string]*draftPermission{}
	get := func(name string) *draftPermission {
		if out[name] == nil {
			out[name] = &draftPermission{}
		}
		return out[name]
	}
	if p.IOS != nil {
		for _, key := range sortedValueKeys(p.IOS.Keys) {
			if name := detect.PermissionForIOSKey(key); name != "" {
				dp := get(name)
				if dp.text == "" {
					dp.text = p.IOS.Keys[key].Value
				}
				if len(dp.platforms) == 0 {
					dp.platforms = append(dp.platforms, "ios")
				}
			}
		}
	}
	if p.Android != nil {
		for _, perm := range p.Android.Permissions {
			if name := detect.PermissionForAndroid(perm.Name); name != "" {
				dp := get(name)
				if len(dp.platforms) == 0 || dp.platforms[len(dp.platforms)-1] != "android" {
					dp.platforms = append(dp.platforms, "android")
				}
			}
		}
	}
	return out
}

func sortedPermKeys(m map[string]*draftPermission) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func sortedValueKeys(m map[string]detect.Value) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func scalar(s string) string {
	if s == "" {
		return `""`
	}
	if strings.ContainsAny(s, "\n\t\r") {
		return strconv.Quote(s)
	}
	out, err := yaml.Marshal(s)
	if err != nil {
		return fmt.Sprintf("%q", s)
	}
	return strings.TrimSuffix(string(out), "\n")
}
