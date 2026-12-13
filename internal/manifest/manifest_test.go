package manifest

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rentonhead/sailyard/internal/detect"
)

func TestUnknownFieldIsAnError(t *testing.T) {
	_, err := Parse([]byte("app:\n  name: X\n  framewrok: flutter\n"), "sailyard.yaml")
	var pe *ParseError
	if !errors.As(err, &pe) {
		t.Fatalf("got %v, want a ParseError", err)
	}
	msg := err.Error()
	if !strings.Contains(msg, `unknown field "framewrok"`) || !strings.Contains(msg, "line 3") {
		t.Errorf("message should name the field and line: %s", msg)
	}
}

func TestEmptyFile(t *testing.T) {
	d, err := Parse(nil, "sailyard.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if d.Line("app") != 0 {
		t.Error("empty file has no lines")
	}
}

func TestLine(t *testing.T) {
	d, err := Parse([]byte("app:\n  name: X\n  links:\n    website: https://example.com\naccounts:\n  sign_in: [email, google]\n"), "sailyard.yaml")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		path []string
		want int
	}{
		{[]string{"app", "name"}, 2},
		{[]string{"app", "links", "website"}, 4},
		{[]string{"app", "links", "privacy_policy"}, 3}, // falls back to the parent
		{[]string{"accounts", "sign_in"}, 6},
		{[]string{"permissions", "camera"}, 1},
	}
	for _, tc := range cases {
		if got := d.Line(tc.path...); got != tc.want {
			t.Errorf("Line(%v) = %d, want %d", tc.path, got, tc.want)
		}
	}
	if got := d.ItemLine(1, "accounts", "sign_in"); got != 6 {
		t.Errorf("ItemLine = %d, want 6", got)
	}
}

func TestValidate(t *testing.T) {
	d, err := Parse([]byte(`app:
  framework: kotlin
  languages: [en, Turkish]
  markets: [TR, Europe]
  links:
    privacy_policy: example.com/privacy
accounts:
  sign_in: [email, myspace]
  deletion: maybe
data:
  - type: email_address
    purposes: [account_management, world_domination]
  - purposes: [analytics]
permissions:
  telepathy:
    reason:
      en: Read your mind.
ads:
  networks: [admob, mystery-ads]
`), "sailyard.yaml")
	if err != nil {
		t.Fatal(err)
	}
	problems := d.Validate([]string{"admob"})
	wantErrors := []string{"framework", "Turkish", "Europe", "privacy_policy", "deletion", "no type", "telepathy"}
	wantWarnings := []string{"myspace", "world_domination", "mystery-ads"}
	var errs, warns []string
	for _, p := range problems {
		if p.Line == 0 {
			t.Errorf("problem without a line: %s", p.Message)
		}
		if p.Warning {
			warns = append(warns, p.Message)
		} else {
			errs = append(errs, p.Message)
		}
	}
	check := func(kind string, got, want []string) {
		if len(got) != len(want) {
			t.Errorf("%d %s, want %d: %q", len(got), kind, len(want), got)
		}
		for _, w := range want {
			if !strings.Contains(strings.Join(got, "\n"), w) {
				t.Errorf("no %s mentions %q", kind, w)
			}
		}
	}
	check("errors", errs, wantErrors)
	check("warnings", warns, wantWarnings)
}

// A draft must always be a valid manifest, whatever the project.
func TestDraftParses(t *testing.T) {
	dirs, err := os.ReadDir("../../testdata/projects")
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range dirs {
		t.Run(dir.Name(), func(t *testing.T) {
			p, err := detect.Detect(filepath.Join("../../testdata/projects", dir.Name()))
			if err != nil {
				t.Fatal(err)
			}
			draft := Draft(p)
			d, err := Parse(draft, "sailyard.yaml")
			if err != nil {
				t.Fatalf("%v\n%s", err, draft)
			}
			for _, prob := range d.Validate(nil) {
				if !prob.Warning {
					t.Errorf("draft has a problem: %s\n%s", prob.Message, draft)
				}
			}
			if d.App.Framework != p.Framework {
				t.Errorf("framework %q, want %q", d.App.Framework, p.Framework)
			}
		})
	}
}

func TestDraftCarriesFacts(t *testing.T) {
	p, err := detect.Detect("../../testdata/projects/flutter-good")
	if err != nil {
		t.Fatal(err)
	}
	d, err := Parse(Draft(p), "sailyard.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(d.Accounts.SignIn, ",") != "apple,google" {
		t.Errorf("sign_in %v", d.Accounts.SignIn)
	}
	if d.Permissions["photos"].Reason["en"] != "Tide Notes shows your photos so you can attach them to a note." {
		t.Errorf("the existing usage description should be the starting reason: %+v", d.Permissions["photos"])
	}
	if d.App.IDs.IOS != "com.example.tideNotes" || d.App.IDs.Android != "com.example.tide_notes" {
		t.Errorf("ids %+v", d.App.IDs)
	}
}

func TestScalarQuoting(t *testing.T) {
	for _, s := range []string{"plain", "yes", "a: b", "# not a comment", "line\nbreak", `"quoted"`, "Çay ve şeker"} {
		d, err := Parse([]byte("app:\n  name: "+scalar(s)+"\n"), "x")
		if err != nil {
			t.Fatalf("%q: %v", s, err)
		}
		if d.App.Name != s {
			t.Errorf("%q came back as %q", s, d.App.Name)
		}
	}
}

func TestValidateUI(t *testing.T) {
	base := "app:\n  name: X\n  framework: swiftui\n"
	cases := map[string]string{
		"ui:\n  language: friendly\n":                        "",
		"ui:\n  language: friendly\n  accent: \"#cf432c\"\n": "",
		"ui:\n  language: fancy\n":                           "ui.language",
		"ui:\n  language: neutral\n  accent: \"#808080\"\n":  "ui.accent",
		"ui:\n  accent: \"#2f6fe4\"\n":                       "ui.language is empty",
	}
	for yml, want := range cases {
		doc, err := Parse([]byte(base+yml), "sailyard.yaml")
		if err != nil {
			t.Fatalf("%q: %v", yml, err)
		}
		var got []string
		for _, p := range doc.Validate(nil) {
			if strings.HasPrefix(p.Message, "ui.") {
				got = append(got, p.Message)
			}
		}
		switch {
		case want == "" && len(got) > 0:
			t.Errorf("%q: unexpected %v", yml, got)
		case want != "" && (len(got) != 1 || !strings.Contains(got[0], want)):
			t.Errorf("%q: got %v, want one problem about %s", yml, got, want)
		}
	}
}
