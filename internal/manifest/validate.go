package manifest

import (
	"fmt"
	"github.com/rentonhead/sailyard/internal/ui/theme"
	"regexp"
	"sort"
	"strings"

	"github.com/rentonhead/sailyard/internal/detect"
)

// Problem is something wrong in the manifest that isn't a syntax error.
type Problem struct {
	Line    int
	Message string
	// Warning is set for values Sailyard doesn't recognise but that may
	// still be right, such as an ad network missing from the catalog.
	Warning bool
}

var (
	frameworks = []string{detect.ReactNative, detect.Flutter, detect.SwiftUI, detect.Compose}
	deletions  = []string{"in_app", "web", "none"}
	signIns    = []string{"email", "phone", "google", "apple", "facebook", "github", "microsoft", "x", "other"}

	// DataTypes is the draft vocabulary for data an app collects. Mapping it
	// to Apple's and Google's categories is still being worked out.
	DataTypes = []string{
		"name", "email_address", "phone_number", "physical_address", "user_id", "device_id",
		"advertising_id", "precise_location", "coarse_location", "photos", "videos", "audio",
		"contacts", "calendar", "health", "fitness", "payment_info", "purchase_history",
		"search_history", "browsing_history", "app_interactions", "crash_data", "performance_data",
		"messages", "other_user_content", "other",
	}
	Purposes = []string{
		"app_functionality", "analytics", "advertising", "personalization", "account_management",
		"diagnostics", "fraud_prevention", "developer_communications", "other",
	}

	languageCode = regexp.MustCompile(`^[a-z]{2,3}(-[A-Za-z0-9]{2,8})*$`)
	marketCode   = regexp.MustCompile(`^([A-Z]{2}|EU|EEA)$`)
)

func oneOf(v string, list []string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// Validate checks values against the vocabulary. Syntax and unknown fields
// are caught earlier, by Parse.
func (d *Doc) Validate(knownAdNetworks []string) []Problem {
	var out []Problem
	add := func(line int, warn bool, format string, a ...any) {
		out = append(out, Problem{line, fmt.Sprintf(format, a...), warn})
	}
	m := d.Manifest

	switch {
	case m.App.Framework == "":
		add(d.Line("app", "framework"), false, "app.framework is empty. Use one of: %s.", strings.Join(frameworks, ", "))
	case !oneOf(m.App.Framework, frameworks):
		add(d.Line("app", "framework"), false, "app.framework %q isn't one of: %s.", m.App.Framework, strings.Join(frameworks, ", "))
	}
	if m.UI != nil {
		lang, err := theme.Find(m.UI.Language)
		switch {
		case m.UI.Language == "":
			add(d.Line("ui"), false, "ui.language is empty. Use one of: %s.", strings.Join(theme.IDs(), ", "))
		case err != nil:
			add(d.Line("ui", "language"), false, "ui.language %q isn't one of: %s.", m.UI.Language, strings.Join(theme.IDs(), ", "))
		case m.UI.Accent != "":
			if _, err := theme.Build(lang, m.UI.Accent); err != nil {
				add(d.Line("ui", "accent"), false, "ui.accent: %v.", err)
			}
		}
	}
	for i, l := range m.App.Languages {
		if !languageCode.MatchString(l) {
			add(d.ItemLine(i, "app", "languages"), false, "app.languages: %q isn't a language code such as en, tr or pt-BR.", l)
		}
	}
	for i, c := range m.App.Markets {
		if !marketCode.MatchString(c) {
			add(d.ItemLine(i, "app", "markets"), false, "app.markets: %q isn't a two-letter country code such as TR, or EU.", c)
		}
	}
	links := map[string]string{
		"website": m.App.Links.Website, "privacy_policy": m.App.Links.PrivacyPolicy,
		"terms": m.App.Links.Terms, "account_deletion": m.App.Links.AccountDeletion,
	}
	for _, k := range []string{"website", "privacy_policy", "terms", "account_deletion"} {
		if v := links[k]; v != "" && !strings.HasPrefix(v, "https://") && !strings.HasPrefix(v, "http://") {
			add(d.Line("app", "links", k), false, "app.links.%s should be a full web address starting with https://.", k)
		}
	}

	if v := m.Accounts.Deletion; v != "" && !oneOf(v, deletions) {
		add(d.Line("accounts", "deletion"), false, "accounts.deletion %q isn't one of: %s.", v, strings.Join(deletions, ", "))
	}
	for i, s := range m.Accounts.SignIn {
		if !oneOf(s, signIns) {
			add(d.ItemLine(i, "accounts", "sign_in"), true, "accounts.sign_in: %q isn't a known sign-in method (%s).", s, strings.Join(signIns, ", "))
		}
	}

	for i, item := range m.Data {
		line := d.ItemLine(i, "data")
		switch {
		case item.Type == "":
			add(line, false, "data entry %d has no type.", i+1)
		case !oneOf(item.Type, DataTypes):
			add(line, true, "data: %q isn't in the data type list yet. Known types: %s.", item.Type, strings.Join(DataTypes, ", "))
		}
		for _, p := range item.Purposes {
			if !oneOf(p, Purposes) {
				add(line, true, "data: purpose %q isn't one of: %s.", p, strings.Join(Purposes, ", "))
			}
		}
	}

	for _, name := range sortedNames(m.Permissions) {
		for _, pl := range m.Permissions[name].Platforms {
			if pl != "ios" && pl != "android" {
				add(d.Line("permissions", name, "platforms"), false, "permissions.%s.platforms: %q should be ios or android.", name, pl)
			}
		}
		if detect.PermissionByName(name) == nil {
			var names []string
			for _, s := range detect.Permissions() {
				names = append(names, s.Name)
			}
			add(d.Line("permissions", name), false, "permissions: %q isn't a permission Sailyard knows. Known names: %s.", name, strings.Join(names, ", "))
		}
	}

	if m.Ads != nil {
		for i, n := range m.Ads.Networks {
			if !oneOf(n, knownAdNetworks) {
				add(d.ItemLine(i, "ads", "networks"), true, "ads.networks: %q isn't in Sailyard's SDK catalog, so it can't be checked.", n)
			}
		}
	}
	return out
}

func sortedNames(m map[string]Permission) []string {
	names := make([]string, 0, len(m))
	for k := range m {
		names = append(names, k)
	}
	sort.Strings(names)
	return names
}
