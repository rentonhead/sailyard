// Package check runs the store readiness rules against a project and its
// sailyard.yaml.
package check

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"time"

	"github.com/rentonhead/sailyard/internal/detect"
	"github.com/rentonhead/sailyard/internal/manifest"
	"github.com/rentonhead/sailyard/rules"
	"go.yaml.in/yaml/v3"
)

// Severity of a finding. The zero value means "use the rule's severity".
type Severity int

const (
	Info Severity = iota + 1
	Warning
	Error
)

func (s Severity) String() string {
	switch s {
	case Info:
		return "info"
	case Warning:
		return "warning"
	case Error:
		return "error"
	}
	return "unknown"
}

func (s Severity) MarshalJSON() ([]byte, error) { return json.Marshal(s.String()) }

func (s *Severity) UnmarshalYAML(n *yaml.Node) error {
	switch n.Value {
	case "info":
		*s = Info
	case "warning":
		*s = Warning
	case "error":
		*s = Error
	default:
		return fmt.Errorf("line %d: severity must be error, warning or info, not %q", n.Line, n.Value)
	}
	return nil
}

// Source is the Apple or Google page a rule is based on.
type Source struct {
	Title   string `yaml:"title" json:"title"`
	URL     string `yaml:"url" json:"url"`
	Section string `yaml:"section" json:"section,omitempty"`
	Checked string `yaml:"checked" json:"checked"`
}

// Rule is a rule's metadata, read from rules/<id>.yaml.
type Rule struct {
	ID        string   `yaml:"id" json:"id"`
	Platforms []string `yaml:"platforms" json:"platforms,omitempty"`
	Severity  Severity `yaml:"severity" json:"severity"`
	Title     string   `yaml:"title" json:"title"`
	Source    *Source  `yaml:"source" json:"source,omitempty"`
	Fix       string   `yaml:"fix" json:"fix"`
	Note      string   `yaml:"note" json:"note,omitempty"`
}

// Finding is one problem found by a rule.
type Finding struct {
	Rule     string   `json:"rule"`
	Severity Severity `json:"severity"`
	Title    string   `json:"title"`
	Message  string   `json:"message"`
	File     string   `json:"file,omitempty"`
	Line     int      `json:"line,omitempty"`
	Fix      string   `json:"fix,omitempty"`
	Source   *Source  `json:"source,omitempty"`
}

// Report is the result of a check run.
type Report struct {
	Root      string        `json:"root"`
	Framework string        `json:"framework"`
	RulesRun  int           `json:"rules_run"`
	Findings  []Finding     `json:"findings"`
	Notes     []string      `json:"notes,omitempty"`
	Elapsed   time.Duration `json:"-"`
}

// Count returns the number of findings with the severity.
func (r *Report) Count(s Severity) int {
	n := 0
	for _, f := range r.Findings {
		if f.Severity == s {
			n++
		}
	}
	return n
}

// Context is what rules look at.
type Context struct {
	Project  *detect.Project
	Manifest *manifest.Doc
	// ManifestFile is the manifest's path relative to the project root.
	ManifestFile string
}

type logic func(c *Context, r *Rule) []Finding

var registry = map[string]logic{}

func register(id string, fn logic) { registry[id] = fn }

// Rules loads the metadata of every rule, sorted by id.
func Rules() ([]*Rule, error) {
	files, err := fs.Glob(rules.FS, "*.yaml")
	if err != nil {
		return nil, err
	}
	var out []*Rule
	for _, f := range files {
		data, err := fs.ReadFile(rules.FS, f)
		if err != nil {
			return nil, err
		}
		r := &Rule{}
		dec := yaml.NewDecoder(strings.NewReader(string(data)))
		dec.KnownFields(true)
		if err := dec.Decode(r); err != nil {
			return nil, fmt.Errorf("rules/%s: %w", f, err)
		}
		if r.ID+".yaml" != f {
			return nil, fmt.Errorf("rules/%s: id %q doesn't match the file name", f, r.ID)
		}
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// Run runs every rule that applies to the project.
func Run(c *Context, all []*Rule) *Report {
	start := time.Now()
	rep := &Report{
		Root:      c.Project.Root,
		Framework: c.Project.Framework,
		Findings:  []Finding{},
		Notes:     c.Project.Notes,
	}
	for _, r := range all {
		if !r.appliesTo(c.Project) {
			continue
		}
		fn, ok := registry[r.ID]
		if !ok {
			continue
		}
		rep.RulesRun++
		for _, f := range fn(c, r) {
			f.Rule, f.Title, f.Source = r.ID, r.Title, r.Source
			if f.Severity == 0 {
				f.Severity = r.Severity
			}
			if f.Fix == "" {
				f.Fix = r.Fix
			}
			rep.Findings = append(rep.Findings, f)
		}
	}
	sort.SliceStable(rep.Findings, func(i, j int) bool {
		a, b := rep.Findings[i], rep.Findings[j]
		if a.Severity != b.Severity {
			return a.Severity > b.Severity
		}
		if a.Rule != b.Rule {
			return a.Rule < b.Rule
		}
		if a.File != b.File {
			return a.File < b.File
		}
		return a.Line < b.Line
	})
	rep.Elapsed = time.Since(start)
	return rep
}

func (r *Rule) appliesTo(p *detect.Project) bool {
	if len(r.Platforms) == 0 {
		return true
	}
	for _, pl := range r.Platforms {
		if (pl == "ios" && p.IOS != nil) || (pl == "android" && p.Android != nil) {
			return true
		}
	}
	return false
}

// Stale reports whether the rule's source was last checked more than six
// months before now.
func (r *Rule) Stale(now time.Time) bool {
	if r.Source == nil {
		return false
	}
	t, err := time.Parse("2006-01-02", r.Source.Checked)
	if err != nil {
		return true
	}
	return now.Sub(t) > 183*24*time.Hour
}

// finding helpers

func at(file string, line int, format string, a ...any) Finding {
	return Finding{File: file, Line: line, Message: fmt.Sprintf(format, a...)}
}

func (c *Context) inManifest(path []string, format string, a ...any) Finding {
	return at(c.ManifestFile, c.Manifest.Line(path...), format, a...)
}
