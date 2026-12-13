// Package sdkcatalog lists the third-party SDKs Sailyard recognises.
package sdkcatalog

import (
	_ "embed"
	"fmt"
	"sync"

	"go.yaml.in/yaml/v3"
)

//go:embed sdks.yaml
var raw []byte

// Entry is one SDK.
type Entry struct {
	ID       string   `yaml:"id"`
	Name     string   `yaml:"name"`
	Category string   `yaml:"category"`
	Provider string   `yaml:"provider"`
	NPM      []string `yaml:"npm"`
	Pub      []string `yaml:"pub"`
	Maven    []string `yaml:"maven"`
	SPM      []string `yaml:"spm"`
	Pods     []string `yaml:"pods"`
}

var (
	once    sync.Once
	entries []Entry
	index   map[string]*Entry
	loadErr error
)

func load() {
	if loadErr = yaml.Unmarshal(raw, &entries); loadErr != nil {
		return
	}
	index = map[string]*Entry{}
	for i := range entries {
		e := &entries[i]
		for eco, pkgs := range map[string][]string{"npm": e.NPM, "pub": e.Pub, "maven": e.Maven, "spm": e.SPM, "pods": e.Pods} {
			for _, p := range pkgs {
				key := eco + ":" + p
				if prev, dup := index[key]; dup {
					loadErr = fmt.Errorf("sdk catalog: %s is listed under both %s and %s", key, prev.ID, e.ID)
					return
				}
				index[key] = e
			}
		}
	}
}

// All returns every entry.
func All() ([]Entry, error) {
	once.Do(load)
	return entries, loadErr
}

// Lookup finds the SDK a package belongs to. Ecosystem is one of npm, pub,
// maven, spm or pods.
func Lookup(ecosystem, pkg string) *Entry {
	once.Do(load)
	if index == nil {
		return nil
	}
	return index[ecosystem+":"+pkg]
}

// ByID finds an entry by its id.
func ByID(id string) *Entry {
	once.Do(load)
	for i := range entries {
		if entries[i].ID == id {
			return &entries[i]
		}
	}
	return nil
}
