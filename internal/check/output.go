package check

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"
)

var frameworkNames = map[string]string{
	"react-native": "React Native",
	"flutter":      "Flutter",
	"swiftui":      "SwiftUI",
	"compose":      "Jetpack Compose",
}

// FrameworkName returns a framework's display name.
func FrameworkName(id string, expo bool) string {
	if id == "react-native" && expo {
		return "React Native (Expo)"
	}
	if n, ok := frameworkNames[id]; ok {
		return n
	}
	return "unknown"
}

type palette struct{ red, yellow, blue, dim, bold, reset string }

func colors(on bool) palette {
	if !on {
		return palette{}
	}
	return palette{"\x1b[31m", "\x1b[33m", "\x1b[34m", "\x1b[2m", "\x1b[1m", "\x1b[0m"}
}

// WriteText prints the report for people.
func WriteText(w io.Writer, rep *Report, expo, color bool) {
	c := colors(color)
	for _, f := range rep.Findings {
		label := map[Severity]string{Error: c.red + "error", Warning: c.yellow + "warning", Info: c.blue + "info"}[f.Severity]
		fmt.Fprintf(w, "%s%s %s%s%s\n", label, c.reset, c.bold, f.Rule, c.reset)
		fmt.Fprintf(w, "  %s\n", f.Message)
		if loc := location(f); loc != "" {
			fmt.Fprintf(w, "  %sat %s%s\n", c.dim, loc, c.reset)
		}
		if f.Fix != "" {
			fmt.Fprintf(w, "  Fix: %s\n", f.Fix)
		}
		if f.Source != nil {
			src := f.Source.Title
			if f.Source.Section != "" {
				src += " " + f.Source.Section
			}
			fmt.Fprintf(w, "  %s%s, %s (checked %s)%s\n", c.dim, src, f.Source.URL, f.Source.Checked, c.reset)
		}
		fmt.Fprintln(w)
	}
	for _, n := range rep.Notes {
		fmt.Fprintf(w, "%snote: %s%s\n", c.dim, n, c.reset)
	}
	if len(rep.Notes) > 0 {
		fmt.Fprintln(w)
	}
	fmt.Fprintf(w, "%s project, %d rules: %s, %s, %s (%s)\n",
		FrameworkName(rep.Framework, expo), rep.RulesRun,
		plural(rep.Count(Error), "error"), plural(rep.Count(Warning), "warning"), plural(rep.Count(Info), "note"),
		rep.Elapsed.Round(time.Millisecond))
}

func location(f Finding) string {
	switch {
	case f.File != "" && f.Line > 0:
		return fmt.Sprintf("%s:%d", f.File, f.Line)
	case f.File != "":
		return f.File
	}
	return ""
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return fmt.Sprintf("%d %ss", n, word)
}

// WriteJSON prints the report for scripts and agents.
func WriteJSON(w io.Writer, rep *Report) error {
	out := struct {
		*Report
		Summary map[string]int `json:"summary"`
	}{rep, map[string]int{"errors": rep.Count(Error), "warnings": rep.Count(Warning), "info": rep.Count(Info)}}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

// WriteSARIF prints the report as SARIF 2.1.0, which GitHub code scanning
// reads.
func WriteSARIF(w io.Writer, rep *Report, all []*Rule, version string) error {
	type msg struct {
		Text string `json:"text"`
	}
	type sarifRule struct {
		ID               string         `json:"id"`
		ShortDescription msg            `json:"shortDescription"`
		Help             msg            `json:"help"`
		HelpURI          string         `json:"helpUri,omitempty"`
		Default          map[string]any `json:"defaultConfiguration"`
	}
	type region struct {
		StartLine int `json:"startLine"`
	}
	type physical struct {
		ArtifactLocation map[string]string `json:"artifactLocation"`
		Region           *region           `json:"region,omitempty"`
	}
	type loc struct {
		PhysicalLocation physical `json:"physicalLocation"`
	}
	type result struct {
		RuleID    string `json:"ruleId"`
		Level     string `json:"level"`
		Message   msg    `json:"message"`
		Locations []loc  `json:"locations"`
	}
	level := map[Severity]string{Error: "error", Warning: "warning", Info: "note"}

	rules := []sarifRule{}
	for _, r := range all {
		sr := sarifRule{ID: r.ID, ShortDescription: msg{r.Title}, Help: msg{r.Fix}, Default: map[string]any{"level": level[r.Severity]}}
		if r.Source != nil {
			sr.HelpURI = r.Source.URL
		}
		rules = append(rules, sr)
	}
	results := []result{}
	for _, f := range rep.Findings {
		file := f.File
		if file == "" {
			file = "sailyard.yaml"
		}
		pl := physical{ArtifactLocation: map[string]string{"uri": strings.TrimPrefix(file, "./")}}
		if f.Line > 0 {
			pl.Region = &region{f.Line}
		}
		text := f.Message
		if f.Fix != "" {
			text += " Fix: " + f.Fix
		}
		results = append(results, result{f.Rule, level[f.Severity], msg{text}, []loc{{pl}}})
	}
	doc := map[string]any{
		"$schema": "https://json.schemastore.org/sarif-2.1.0.json",
		"version": "2.1.0",
		"runs": []any{map[string]any{
			"tool": map[string]any{"driver": map[string]any{
				"name":           "sailyard",
				"version":        version,
				"informationUri": "https://github.com/rentonhead/sailyard",
				"rules":          rules,
			}},
			"results": results,
		}},
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(doc)
}

// WriteRuleList prints every rule with its source and when it was checked.
func WriteRuleList(w io.Writer, all []*Rule, now time.Time) {
	for _, r := range all {
		fmt.Fprintf(w, "%-34s %-8s %s\n", r.ID, r.Severity, r.Title)
		if r.Source != nil {
			stale := ""
			if r.Stale(now) {
				stale = "  STALE: re-check the source"
			}
			fmt.Fprintf(w, "%-34s %-8s %s (checked %s)%s\n", "", "", r.Source.URL, r.Source.Checked, stale)
		}
	}
}
