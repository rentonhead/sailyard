// Package manifest reads and validates sailyard.yaml, the file that records
// the facts about an app: what it collects, what it asks for and where it's
// sold.
package manifest

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"
)

// FileName is the manifest's name at the project root.
const FileName = "sailyard.yaml"

// Manifest mirrors sailyard.yaml. The format is a draft and will change
// before 1.0.
type Manifest struct {
	App         App                   `yaml:"app"`
	Accounts    Accounts              `yaml:"accounts"`
	Data        []DataItem            `yaml:"data"`
	Permissions map[string]Permission `yaml:"permissions"`
	Payments    Payments              `yaml:"payments"`
	Ads         *Ads                  `yaml:"ads"`
	Tracking    bool                  `yaml:"tracking"`
	UI          *UI                   `yaml:"ui"`
}

// UI picks the UI kit's design language and, optionally, the brand colour.
type UI struct {
	Language string `yaml:"language"`
	Accent   string `yaml:"accent"`
}

type App struct {
	Name      string    `yaml:"name"`
	Framework string    `yaml:"framework"`
	IDs       IDs       `yaml:"ids"`
	Publisher Publisher `yaml:"publisher"`
	Links     Links     `yaml:"links"`
	Markets   []string  `yaml:"markets"`
	Languages []string  `yaml:"languages"`
	Audience  Audience  `yaml:"audience"`
}

type IDs struct {
	IOS     string `yaml:"ios"`
	Android string `yaml:"android"`
}

type Publisher struct {
	Name           string `yaml:"name"`
	Country        string `yaml:"country"`
	PrivacyContact string `yaml:"privacy_contact"`
}

type Links struct {
	Website         string `yaml:"website"`
	PrivacyPolicy   string `yaml:"privacy_policy"`
	Terms           string `yaml:"terms"`
	AccountDeletion string `yaml:"account_deletion"`
}

type Audience struct {
	MinAge int `yaml:"min_age"`
}

type Accounts struct {
	SignIn   []string `yaml:"sign_in"`
	Deletion string   `yaml:"deletion"`
}

type DataItem struct {
	Type         string   `yaml:"type"`
	Purposes     []string `yaml:"purposes"`
	LinkedToUser *bool    `yaml:"linked_to_user"`
	LeavesDevice *bool    `yaml:"leaves_device"`
	Via          string   `yaml:"via"`
}

type Permission struct {
	Reason map[string]string `yaml:"reason"`
	// Platforms limits the permission to ios or android. Empty means both.
	Platforms []string `yaml:"platforms"`
	// CoreFunction says the permission is needed for the app's core
	// function. Google Play asks for this for broad photo and video access.
	CoreFunction bool `yaml:"core_function"`
}

type Payments struct {
	InAppPurchases bool `yaml:"in_app_purchases"`
	Subscriptions  bool `yaml:"subscriptions"`
}

type Ads struct {
	Networks     []string `yaml:"networks"`
	Personalized bool     `yaml:"personalized"`
}

// Doc is a loaded manifest, which also knows the line of every field.
type Doc struct {
	Manifest
	Path string
	root *yaml.Node
}

// Load reads and parses a manifest file.
func Load(path string) (*Doc, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(data, path)
}

// Parse parses manifest data. Unknown fields are an error, so typos don't
// pass silently.
func Parse(data []byte, path string) (*Doc, error) {
	d := &Doc{Path: path}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&d.Manifest); err != nil && !errors.Is(err, io.EOF) {
		return nil, &ParseError{Path: path, Err: err}
	}
	var n yaml.Node
	if err := yaml.Unmarshal(data, &n); err == nil && len(n.Content) > 0 {
		d.root = n.Content[0]
	}
	return d, nil
}

// ParseError is a syntax or schema error in the manifest.
type ParseError struct {
	Path string
	Err  error
}

var yamlFieldErr = regexp.MustCompile(`field (\S+) not found in type manifest\.(\w+)`)
var yamlTypeName = regexp.MustCompile(`into manifest\.\w+`)

func (e *ParseError) Error() string {
	msg := e.Err.Error()
	msg = strings.TrimPrefix(msg, "yaml: ")
	msg = strings.TrimPrefix(msg, "unmarshal errors:\n  ")
	msg = strings.ReplaceAll(msg, "\n  ", "; ")
	msg = yamlFieldErr.ReplaceAllString(msg, `unknown field "$1"`)
	msg = yamlTypeName.ReplaceAllString(msg, "here")
	return fmt.Sprintf("%s: %s", e.Path, msg)
}

func (e *ParseError) Unwrap() error { return e.Err }

// Line returns the line of the field at path, such as Line("accounts",
// "sign_in"). If the field is missing it returns the line of the nearest
// parent that exists, and 0 if there's none.
func (d *Doc) Line(path ...string) int {
	n, line := d.root, 0
	if n != nil {
		line = 1
	}
	for _, key := range path {
		if n == nil || n.Kind != yaml.MappingNode {
			return line
		}
		var next *yaml.Node
		for i := 0; i+1 < len(n.Content); i += 2 {
			if n.Content[i].Value == key {
				line = n.Content[i].Line
				next = n.Content[i+1]
				break
			}
		}
		if next == nil {
			return line
		}
		n = next
	}
	return line
}

// ItemLine returns the line of the i-th item of the list at path.
func (d *Doc) ItemLine(i int, path ...string) int {
	n := d.root
	for _, key := range path {
		if n == nil || n.Kind != yaml.MappingNode {
			return d.Line(path...)
		}
		var next *yaml.Node
		for j := 0; j+1 < len(n.Content); j += 2 {
			if n.Content[j].Value == key {
				next = n.Content[j+1]
				break
			}
		}
		n = next
	}
	if n == nil || n.Kind != yaml.SequenceNode || i >= len(n.Content) {
		return d.Line(path...)
	}
	return n.Content[i].Line
}

// On reports whether the permission applies to the platform.
func (p Permission) On(platform string) bool {
	if len(p.Platforms) == 0 {
		return true
	}
	for _, pl := range p.Platforms {
		if pl == platform {
			return true
		}
	}
	return false
}

// Languages returns the app's languages, defaulting to English.
func (m *Manifest) Languages() []string {
	if len(m.App.Languages) == 0 {
		return []string{"en"}
	}
	return m.App.Languages
}

// HasSignIn reports whether people can create or sign in to an account.
func (m *Manifest) HasSignIn() bool { return len(m.Accounts.SignIn) > 0 }

// Via reports whether a data entry names the SDK.
func (m *Manifest) Via(sdk string) bool {
	for _, d := range m.Data {
		if d.Via == sdk {
			return true
		}
	}
	return false
}
