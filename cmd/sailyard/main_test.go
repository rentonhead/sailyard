package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

const projects = "../../testdata/projects"

// copyProject copies a test project to a temporary folder, without its
// sailyard.yaml, so commands can write to it.
func copyProject(t *testing.T, name string) string {
	t.Helper()
	src := filepath.Join(projects, name)
	dst := t.TempDir()
	err := filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if rel == "sailyard.yaml" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dst
}

func runCLI(args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := run(args, &out, &errb)
	return code, out.String(), errb.String()
}

func TestInitNeverOverwrites(t *testing.T) {
	dir := copyProject(t, "flutter-good")
	code, out, errOut := runCLI("init", dir)
	if code != 0 {
		t.Fatalf("init exited %d: %s", code, errOut)
	}
	if !strings.Contains(out, "Flutter project") {
		t.Errorf("unexpected output: %s", out)
	}
	path := filepath.Join(dir, "sailyard.yaml")
	if err := os.WriteFile(path, []byte("app:\n  name: Mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, errOut = runCLI("init", dir)
	if code != 2 || !strings.Contains(errOut, "never overwrites") {
		t.Errorf("second init exited %d: %s", code, errOut)
	}
	if data, _ := os.ReadFile(path); string(data) != "app:\n  name: Mine\n" {
		t.Error("init changed an existing sailyard.yaml")
	}
}

func TestInitThenCheck(t *testing.T) {
	dir := copyProject(t, "compose-good")
	if code, _, errOut := runCLI("init", dir); code != 0 {
		t.Fatal(errOut)
	}
	// A fresh draft has empty links, so the check must report them.
	code, out, _ := runCLI("check", dir)
	if code != 1 || !strings.Contains(out, "play.privacy-policy") {
		t.Errorf("check on a fresh draft exited %d:\n%s", code, out)
	}
}

// A permission only one platform asks for mustn't make the other
// platform's rules complain, straight after init.
func TestInitOnePlatformPermission(t *testing.T) {
	dir := copyProject(t, "flutter-good")
	if code, _, errOut := runCLI("init", dir); code != 0 {
		t.Fatal(errOut)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "sailyard.yaml"))
	if !strings.Contains(string(data), "platforms: [android]") {
		t.Errorf("draft should limit microphone to Android:\n%s", data)
	}
	_, out, _ := runCLI("check", dir)
	if strings.Contains(out, "apple.purpose-strings") {
		t.Errorf("an Android-only permission produced an iOS finding:\n%s", out)
	}
}

func TestCheckExitCodes(t *testing.T) {
	cases := []struct {
		args []string
		code int
	}{
		{[]string{"check", filepath.Join(projects, "rn-good")}, 0},
		{[]string{"check", filepath.Join(projects, "rn-bad")}, 1},
		{[]string{"check", "--format", "json", filepath.Join(projects, "rn-bad")}, 1},
		{[]string{"check", filepath.Join(projects, "rn-bad"), "--format", "sarif"}, 1},
		{[]string{"check", "--format", "xml", filepath.Join(projects, "rn-good")}, 2},
		{[]string{"check", t.TempDir()}, 2},
		{[]string{"check", "a", "b"}, 2},
		{[]string{"check", "-h"}, 0},
		{[]string{"check", "--nope"}, 2},
		{[]string{"check", filepath.Join(projects, "expo-config-only")}, 1},
		{[]string{"check", "--rules"}, 0},
		{[]string{"doctor", filepath.Join(projects, "expo-good")}, 0},
		{[]string{"version"}, 0},
		{[]string{"launch"}, 2},
	}
	for _, tc := range cases {
		if code, out, errOut := runCLI(tc.args...); code != tc.code {
			t.Errorf("%v exited %d, want %d\n%s%s", tc.args, code, tc.code, out, errOut)
		}
	}
	dir := copyProject(t, "rn-good")
	code, _, errOut := runCLI("check", dir)
	if code != 2 || !strings.Contains(errOut, "sailyard init") {
		t.Errorf("check without a manifest exited %d: %s", code, errOut)
	}
}

// TestPerformance checks the targets in docs/design.md. Timing is noisy on
// shared machines, so it only runs when SAILYARD_PERF is set.
func TestPerformance(t *testing.T) {
	if os.Getenv("SAILYARD_PERF") == "" {
		t.Skip("set SAILYARD_PERF=1 to run")
	}
	bin := filepath.Join(t.TempDir(), "sailyard")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	median := func(args ...string) time.Duration {
		var times []time.Duration
		for i := 0; i < 31; i++ {
			start := time.Now()
			_ = exec.Command(bin, args...).Run()
			times = append(times, time.Since(start))
		}
		sort.Slice(times, func(i, j int) bool { return times[i] < times[j] })
		return times[len(times)/2]
	}
	start := median("version")
	check := median("check", filepath.Join(projects, "expo-bad"))
	t.Logf("cold start %v, check %v", start, check)
	if start > 20*time.Millisecond {
		t.Errorf("cold start took %v, target is under 20ms", start)
	}
	if check > 2*time.Second {
		t.Errorf("check took %v, target is under 2s", check)
	}
}
