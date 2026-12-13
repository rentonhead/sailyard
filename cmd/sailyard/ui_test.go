package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUIInit(t *testing.T) {
	cases := map[string][]string{
		"swiftui-good": {"Lantern/Theme/AppTheme.swift", "Lantern/Theme/AppIcon.swift"},
		"compose-good": {"app/src/main/java/com/example/tidenotes/ui/theme/AppTheme.kt"},
		"flutter-good": {"lib/theme/app_theme.dart", "lib/theme/app_icons.dart"},
		"expo-good":    {"theme/index.ts", "components/Button.tsx", "components/TabBar.tsx"},
	}
	for name, want := range cases {
		dir := copyProject(t, name)
		code, out, errOut := runCLI("ui", "init", dir, "--language", "editorial")
		if code != 0 {
			t.Fatalf("%s: exit %d\n%s%s", name, code, out, errOut)
		}
		for _, f := range append(want, "ui/tokens/resolver.json") {
			if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
				t.Errorf("%s: %s wasn't written", name, f)
			}
		}
		if !strings.Contains(out, "Editorial") {
			t.Errorf("%s: output doesn't name the language:\n%s", name, out)
		}
		// A second run must not touch anything.
		before, _ := os.ReadFile(filepath.Join(dir, want[0]))
		if code, _, errOut := runCLI("ui", "init", dir, "--language", "modern"); code != 1 || !strings.Contains(errOut, "never overwrites") {
			t.Errorf("%s: second run exit %d: %s", name, code, errOut)
		}
		after, _ := os.ReadFile(filepath.Join(dir, want[0]))
		if string(before) != string(after) {
			t.Errorf("%s: second run changed %s", name, want[0])
		}
	}
}

func TestUIInitReadsManifest(t *testing.T) {
	dir := copyProject(t, "flutter-good")
	manifest := "app:\n  name: Tide\n  framework: flutter\nui:\n  language: technical\n  accent: \"#7a3cff\"\n"
	if err := os.WriteFile(filepath.Join(dir, "sailyard.yaml"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := runCLI("ui", "init", "--dry-run", dir)
	if code != 0 || !strings.Contains(out, "Technical theme (accent #7a3cff)") || !strings.Contains(out, "Would write") {
		t.Fatalf("exit %d\n%s%s", code, out, errOut)
	}
	if _, err := os.Stat(filepath.Join(dir, "lib/theme/app_theme.dart")); err == nil {
		t.Error("--dry-run wrote a file")
	}
}

func TestUICommands(t *testing.T) {
	if code, out, _ := runCLI("ui", "languages"); code != 0 || !strings.Contains(out, "friendly") {
		t.Errorf("ui languages: exit %d\n%s", code, out)
	}
	if code, out, _ := runCLI("ui", "preview"); code != 0 || !strings.Contains(out, "<!DOCTYPE html>") || strings.Count(out, "<section>") < 5 {
		t.Errorf("ui preview: exit %d", code)
	}
	if code, _, errOut := runCLI("ui", "init", copyProject(t, "rn-good"), "--language", "nope"); code != 2 || !strings.Contains(errOut, "no design language") {
		t.Errorf("bad language: exit %d: %s", code, errOut)
	}
	if code, _, _ := runCLI("ui"); code != 2 {
		t.Errorf("bare ui: exit %d", code)
	}
}

// A broken sailyard.yaml must stop ui init rather than fall back to the
// default language, which "never overwrites" would then make permanent.
func TestUIInitBrokenManifest(t *testing.T) {
	dir := copyProject(t, "flutter-good")
	if err := os.WriteFile(filepath.Join(dir, "sailyard.yaml"), []byte("ui:\n  language: friendly\n  colour: red\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, errOut := runCLI("ui", "init", dir)
	if code != 2 || !strings.Contains(errOut, "sailyard.yaml") {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if _, err := os.Stat(filepath.Join(dir, "lib/theme/app_theme.dart")); err == nil {
		t.Error("a theme was written")
	}
	// Flags still work.
	if code, _, errOut := runCLI("ui", "init", dir, "--language", "friendly", "--accent", "#cf432c"); code != 0 {
		t.Errorf("with flags: exit %d: %s", code, errOut)
	}
}
