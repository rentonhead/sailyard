package sdkcatalog

import (
	"regexp"
	"testing"
)

var idPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func TestCatalog(t *testing.T) {
	all, err := All()
	if err != nil {
		t.Fatal(err)
	}
	categories := map[string]bool{"ads": true, "analytics": true, "attribution": true, "crash_reporting": true,
		"payments": true, "sign_in": true, "consent": true, "att": true}
	seen := map[string]bool{}
	for _, e := range all {
		if !idPattern.MatchString(e.ID) || seen[e.ID] {
			t.Errorf("bad or duplicate id %q", e.ID)
		}
		seen[e.ID] = true
		if e.Name == "" || !categories[e.Category] {
			t.Errorf("%s: needs a name and a known category, has %q", e.ID, e.Category)
		}
		if (e.Category == "sign_in") != (e.Provider != "") {
			t.Errorf("%s: provider is for sign-in SDKs only", e.ID)
		}
		if len(e.NPM)+len(e.Pub)+len(e.Maven)+len(e.SPM)+len(e.Pods) == 0 {
			t.Errorf("%s has no packages", e.ID)
		}
	}
	if e := Lookup("pub", "sentry_flutter"); e == nil || e.ID != "sentry" {
		t.Errorf("lookup failed: %+v", e)
	}
	if Lookup("npm", "left-pad") != nil {
		t.Error("unknown packages shouldn't match")
	}
}
