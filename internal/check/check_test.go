package check

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/rentonhead/sailyard/internal/detect"
	"github.com/rentonhead/sailyard/internal/manifest"
)

const projects = "../../testdata/projects"

func runFixture(t *testing.T, dir string) *Report {
	t.Helper()
	p, err := detect.Detect(dir)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := manifest.Load(filepath.Join(dir, manifest.FileName))
	if err != nil {
		t.Fatal(err)
	}
	all, err := Rules()
	if err != nil {
		t.Fatal(err)
	}
	return Run(&Context{Project: p, Manifest: doc, ManifestFile: manifest.FileName}, all)
}

func summary(rep *Report) []string {
	var out []string
	for _, f := range rep.Findings {
		out = append(out, f.Severity.String()+" "+f.Rule)
	}
	sort.Strings(out)
	return out
}

// Every framework has a project that passes every rule and one that breaks
// as many as it can. The expected lists are the whole result, so a rule
// that starts firing where it shouldn't fails the test too.
func TestFixtures(t *testing.T) {
	cases := map[string][]string{
		"swiftui-good": nil,
		"swiftui-bad": {
			"error apple.account-deletion",
			"error apple.privacy-policy-link",
			"error apple.purpose-strings", // camera listed but no key
			"error apple.purpose-strings", // empty location text
			"error apple.tracking-transparency",
			"info apple.export-compliance-key",
			"warning apple.privacy-manifest",
			"warning manifest.permission-undeclared",
			"warning manifest.schema",
			"warning manifest.sdk-undeclared",
		},
		"compose-good": nil,
		"compose-bad": {
			"error play.account-deletion",
			"error play.privacy-policy",
			"error play.target-api-level",
			"warning manifest.code-disagrees",
			"warning manifest.permission-undeclared", // RECORD_AUDIO
			"warning manifest.permission-undeclared", // no Turkish reason
			"warning manifest.sdk-undeclared",
			"warning play.photo-video-permissions",
		},
		"flutter-good": nil,
		"flutter-bad": {
			"error apple.privacy-policy-link",
			"error manifest.code-disagrees",
			"error play.privacy-policy",
			"info apple.export-compliance-key",
			"info apple.privacy-manifest",
			"info play.target-api-level",
			"warning manifest.code-disagrees",
			"warning manifest.permission-undeclared",
			"warning manifest.sdk-undeclared",
		},
		"rn-good": nil,
		"rn-bad": {
			"error apple.purpose-strings",
			"error play.target-api-level",
			"warning apple.privacy-manifest",
			"warning manifest.sdk-undeclared",
		},
		"expo-good": nil,
		// app.config.ts is code, so there's nothing to check. That must not pass.
		"expo-config-only": {"error project.readable"},
		"expo-bad": {
			"error apple.account-deletion",
			"error apple.privacy-policy-link",
			"error play.account-deletion",
			"error play.account-deletion",
			"error play.privacy-policy",
			"error play.target-api-level",
			"info apple.export-compliance-key",
			"info apple.privacy-manifest",
			"warning apple.purpose-strings",
			"warning manifest.code-disagrees",
			"warning manifest.permission-undeclared",
			"warning manifest.sdk-undeclared",
			"warning play.photo-video-permissions",
		},
	}
	for name, want := range cases {
		t.Run(name, func(t *testing.T) {
			rep := runFixture(t, filepath.Join(projects, name))
			got := summary(rep)
			sort.Strings(want)
			if strings.Join(got, "\n") != strings.Join(want, "\n") {
				var detail bytes.Buffer
				WriteText(&detail, rep, false, false)
				t.Errorf("findings differ\n got: %q\nwant: %q\n\n%s", got, want, detail.String())
			}
		})
	}
}

func TestEveryFixtureIsCovered(t *testing.T) {
	entries, err := os.ReadDir(projects)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			n++
		}
	}
	if n != 11 {
		t.Errorf("found %d test projects; update TestFixtures when adding one", n)
	}
}

func TestRuleMetadata(t *testing.T) {
	all, err := Rules()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, r := range all {
		seen[r.ID] = true
		if registry[r.ID] == nil {
			t.Errorf("%s has metadata but no logic", r.ID)
		}
		if r.Title == "" || r.Fix == "" || r.Severity == 0 {
			t.Errorf("%s needs a title, a fix and a severity", r.ID)
		}
		storeRule := strings.HasPrefix(r.ID, "apple.") || strings.HasPrefix(r.ID, "play.")
		if storeRule {
			if r.Source == nil || r.Source.URL == "" || r.Source.Title == "" {
				t.Errorf("%s is a store rule and needs a source", r.ID)
				continue
			}
			if _, err := time.Parse("2006-01-02", r.Source.Checked); err != nil {
				t.Errorf("%s: checked date %q isn't YYYY-MM-DD", r.ID, r.Source.Checked)
			}
			if !strings.HasPrefix(r.Source.URL, "https://developer.apple.com/") && !strings.HasPrefix(r.Source.URL, "https://support.google.com/") {
				t.Errorf("%s: source %s isn't an Apple or Google page", r.ID, r.Source.URL)
			}
		}
		for _, p := range r.Platforms {
			if p != "ios" && p != "android" {
				t.Errorf("%s: unknown platform %q", r.ID, p)
			}
		}
	}
	for id := range registry {
		if !seen[id] {
			t.Errorf("%s has logic but no rules/%s.yaml", id, id)
		}
	}
}

func TestStale(t *testing.T) {
	r := &Rule{Source: &Source{Checked: "2026-01-01"}}
	if r.Stale(time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)) {
		t.Error("four months old shouldn't be stale")
	}
	if !r.Stale(time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)) {
		t.Error("seven months old should be stale")
	}
}

func TestSecretsTracked(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir := t.TempDir()
	files := map[string]string{
		"release.jks":                    "x",
		"android/app/debug.keystore":     "x",
		"ios/AuthKey_ABC123.p8":          "x",
		".env":                           "API_KEY=x",
		".env.example":                   "API_KEY=",
		"keys/play-service-account.json": `{"type": "service_account", "private_key": "x"}`,
		"assets/strings.json":            `{"hello": "world"}`,
	}
	for name, body := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "-f", "."}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	got := map[string]Severity{}
	for _, f := range secretsTracked(&Context{Project: &detect.Project{Root: dir}}, &Rule{}) {
		got[f.File] = f.Severity
	}
	want := map[string]Severity{
		"release.jks":                    0,
		"ios/AuthKey_ABC123.p8":          0,
		".env":                           Warning,
		"keys/play-service-account.json": 0,
	}
	if len(got) != len(want) {
		t.Errorf("got %v, want %v", got, want)
	}
	for f, sev := range want {
		if s, ok := got[f]; !ok || s != sev {
			t.Errorf("%s: got %v (found %v), want %v", f, s, ok, sev)
		}
	}
}

func TestOutputs(t *testing.T) {
	rep := runFixture(t, filepath.Join(projects, "compose-bad"))
	all, _ := Rules()

	var buf bytes.Buffer
	if err := WriteSARIF(&buf, rep, all, "test"); err != nil {
		t.Fatal(err)
	}
	var sarif struct {
		Version string `json:"version"`
		Runs    []struct {
			Tool struct {
				Driver struct {
					Rules []struct{ ID string } `json:"rules"`
				} `json:"driver"`
			} `json:"tool"`
			Results []struct {
				RuleID    string `json:"ruleId"`
				Level     string `json:"level"`
				Locations []struct {
					PhysicalLocation struct {
						ArtifactLocation struct{ URI string } `json:"artifactLocation"`
					} `json:"physicalLocation"`
				} `json:"locations"`
			} `json:"results"`
		} `json:"runs"`
	}
	if err := json.Unmarshal(buf.Bytes(), &sarif); err != nil {
		t.Fatal(err)
	}
	if sarif.Version != "2.1.0" || len(sarif.Runs) != 1 {
		t.Fatalf("unexpected SARIF shape: %s", buf.String())
	}
	if len(sarif.Runs[0].Results) != len(rep.Findings) || len(sarif.Runs[0].Tool.Driver.Rules) != len(all) {
		t.Errorf("SARIF has %d results and %d rules", len(sarif.Runs[0].Results), len(sarif.Runs[0].Tool.Driver.Rules))
	}
	for _, r := range sarif.Runs[0].Results {
		if len(r.Locations) == 0 || r.Locations[0].PhysicalLocation.ArtifactLocation.URI == "" {
			t.Errorf("%s has no location", r.RuleID)
		}
	}

	buf.Reset()
	if err := WriteJSON(&buf, rep); err != nil {
		t.Fatal(err)
	}
	var js struct {
		Findings []struct{ Rule, Severity string }
		Summary  map[string]int
	}
	if err := json.Unmarshal(buf.Bytes(), &js); err != nil {
		t.Fatal(err)
	}
	if js.Summary["errors"] != rep.Count(Error) || len(js.Findings) != len(rep.Findings) {
		t.Errorf("JSON summary %v doesn't match the report", js.Summary)
	}
	if js.Findings[0].Severity != "error" {
		t.Errorf("errors should come first, got %q", js.Findings[0].Severity)
	}
}
