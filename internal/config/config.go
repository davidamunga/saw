// Package config reads saw.json, the one file that ties saw to a project, and, when saw.json lists
// no apps, the apps in tie.json.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

const FileName = "saw.json"

type Config struct {
	Path     string         `json:"-"`
	AppsFrom string         `json:"-"` // the file the apps came from: saw.json or tie.json
	Apps     map[string]App `json:"apps"`
	ScopeSet []string       `json:"scopes"`
	Android  struct {
		// Tag is the logcat tag for a scope, e.g. "Example{Scope}". Empty: the app has no tag convention.
		Tag string `json:"tag"`
	} `json:"android"`
	IOS struct {
		// Subsystem is the app's Logger subsystem; scopes are its categories. Default "{bundle}".
		Subsystem string `json:"subsystem"`
	} `json:"ios"`
}

type App struct {
	Name    string `json:"-"`
	Android string `json:"android"` // package name
	IOS     string `json:"ios"`     // bundle id
	Process string `json:"process"` // iOS executable; looked up on the device when empty

	// The other builds of the app, from tie.json: one per Xcode configuration or Gradle build
	// type with an id suffix, e.g. {Debug com.example.notes.debug}.
	AndroidBuilds []Build `json:"-"`
	IOSBuilds     []Build `json:"-"`
}

// Build is one build of an app with its own id.
type Build struct {
	Name string // Xcode configuration or Gradle build type
	ID   string
}

// Find walks up from dir to the nearest saw.json. It returns "" when there is none.
func Find(dir string) string { return findFile(dir, FileName) }

func findFile(dir, name string) string {
	for {
		p := filepath.Join(dir, name)
		if _, err := os.Stat(p); err == nil {
			return p
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// Load reads path, or finds saw.json from the working directory when path is empty.
// No file is fine: `saw` then works from --app ids alone.
func Load(path string) (*Config, error) {
	wd, _ := os.Getwd()
	c, err := loadSaw(path, wd)
	if err != nil {
		return nil, err
	}
	if len(c.Apps) > 0 {
		c.AppsFrom = c.Path
		return c, nil
	}
	// saw.json lists no apps: take them from tie.json, which keeps the same ids for tie.
	if tie := findFile(wd, TieFileName); tie != "" {
		if c.Apps, err = loadTie(tie); err != nil {
			return nil, err
		}
		c.AppsFrom = tie
	}
	return c, nil
}

func loadSaw(path, wd string) (*Config, error) {
	if path == "" {
		path = Find(wd)
		if path == "" {
			return &Config{}, nil
		}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	c := &Config{}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields() // a misspelled key is an error, not silently ignored
	if err := dec.Decode(c); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	c.Path = path
	for name, app := range c.Apps {
		if app.Android == "" && app.IOS == "" {
			return nil, fmt.Errorf("%s: app %q needs an android package or ios bundle id", path, name)
		}
		app.Name = name
		c.Apps[name] = app
	}
	return c, nil
}

func (c *Config) appNames() []string {
	names := make([]string, 0, len(c.Apps))
	for n := range c.Apps {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// App resolves --app: a name from saw.json, or a package/bundle id used as-is on both platforms.
// With no --app, the only configured app.
func (c *Config) App(name string) (App, error) {
	if name == "" {
		switch len(c.Apps) {
		case 1:
			return c.Apps[c.appNames()[0]], nil
		case 0:
			return App{}, errors.New("pass --app <package or bundle id> (no saw.json or tie.json found)")
		default:
			return App{}, fmt.Errorf("pass --app (one of: %s)", strings.Join(c.appNames(), ", "))
		}
	}
	if app, ok := c.Apps[name]; ok {
		return app, nil
	}
	if strings.Contains(name, ".") {
		return App{Name: name, Android: name, IOS: name}, nil
	}
	if len(c.Apps) == 0 {
		return App{}, fmt.Errorf("unknown app %q: pass a package or bundle id, or add it to saw.json", name)
	}
	in := ""
	if c.AppsFrom != "" {
		in = " in " + filepath.Base(c.AppsFrom)
	}
	return App{}, fmt.Errorf("unknown app %q%s (one of: %s)", name, in, strings.Join(c.appNames(), ", "))
}

// Scopes resolves --scope. With none chosen, every configured scope and chosen=false.
func (c *Config) Scopes(selected []string) (scopes []string, chosen bool, err error) {
	if len(selected) == 0 {
		return c.ScopeSet, false, nil
	}
	for _, a := range selected {
		if len(c.ScopeSet) > 0 && !slices.Contains(c.ScopeSet, a) {
			return nil, false, fmt.Errorf("unknown scope %q (one of: %s)", a, strings.Join(c.ScopeSet, ", "))
		}
		if !slices.Contains(scopes, a) {
			scopes = append(scopes, a)
		}
	}
	return scopes, true, nil
}

// TagFor maps a scope to its logcat tag, or is nil when the project has no tag convention.
func (c *Config) TagFor() func(string) string {
	tmpl := c.Android.Tag
	if tmpl == "" {
		return nil
	}
	return func(scope string) string {
		title := scope
		if scope != "" {
			title = strings.ToUpper(scope[:1]) + scope[1:]
		}
		return strings.NewReplacer("{Scope}", title, "{scope}", scope, "{SCOPE}", strings.ToUpper(scope)).Replace(tmpl)
	}
}

// Subsystem is the app's iOS Logger subsystem, or "" when the project doesn't log to one.
// A saw.json with scopes implies the convention: subsystem = bundle id, scope = category.
func (c *Config) Subsystem(app App) string {
	tmpl := c.IOS.Subsystem
	if tmpl == "" {
		if len(c.ScopeSet) == 0 {
			return ""
		}
		tmpl = "{bundle}"
	}
	return strings.ReplaceAll(tmpl, "{bundle}", app.IOS)
}
