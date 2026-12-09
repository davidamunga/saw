package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const tieJSON = `{
  "$schema": "https://github.com/davidamunga/tie/releases/latest/download/tie.schema.json",
  "version": 1,
  "apps": {
    "notes": {
      "ios": {"id": "com.example.notes", "path": "ios/Notes",
        "configurations": {"Debug": {"idSuffix": ".debug"}, "Release": {}}},
      "android": {"id": "com.example.notes", "path": "android/app",
        "buildTypes": {"debug": {"idSuffix": ".debug"}, "staging": {"idSuffix": ".staging"}, "release": {}}}
    },
    "admin": {"android": {"id": "com.example.admin", "path": "admin"}}
  },
  "strings": {"source": "strings", "base": "en-US"},
  "versions": {"source": "version.json"}
}`

// inProject writes files to a new folder and runs the rest of the test from a subfolder of it.
func inProject(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	sub := filepath.Join(root, "ios", "Notes")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(sub)
	return root
}

func TestTieOnly(t *testing.T) {
	root := inProject(t, map[string]string{TieFileName: tieJSON})
	c, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if c.AppsFrom != filepath.Join(root, TieFileName) {
		t.Errorf("apps from %q", c.AppsFrom)
	}
	notes, err := c.App("notes")
	if err != nil {
		t.Fatal(err)
	}
	want := App{Name: "notes", Android: "com.example.notes", IOS: "com.example.notes",
		AndroidBuilds: []Build{{"debug", "com.example.notes.debug"}, {"staging", "com.example.notes.staging"}},
		IOSBuilds:     []Build{{"Debug", "com.example.notes.debug"}}}
	if !reflect.DeepEqual(notes, want) {
		t.Errorf("got  %+v\nwant %+v", notes, want)
	}
	admin, _ := c.App("admin")
	if admin.Android != "com.example.admin" || admin.IOS != "" || admin.AndroidBuilds != nil {
		t.Errorf("admin: %+v", admin)
	}
	if _, err := c.App("nope"); err == nil || !strings.Contains(err.Error(), "tie.json") {
		t.Errorf("unknown app should name tie.json: %v", err)
	}
	if _, err := c.App(""); err == nil {
		t.Error("two apps: --app should be required")
	}
	if c.Subsystem(notes) != "" || c.TagFor() != nil {
		t.Error("tie.json brings no scopes or tags")
	}
}

func TestSawAppsWinOverTie(t *testing.T) {
	inProject(t, map[string]string{
		TieFileName: tieJSON,
		FileName:    `{"apps": {"main": {"android": "com.example.app"}}, "scopes": ["api"]}`,
	})
	c, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.App("notes"); err == nil {
		t.Error("saw.json lists apps, so tie.json's are ignored")
	}
	if app, err := c.App(""); err != nil || app.Android != "com.example.app" {
		t.Errorf("got %+v %v", app, err)
	}
	if filepath.Base(c.AppsFrom) != FileName {
		t.Errorf("apps from %q", c.AppsFrom)
	}
}

func TestSawScopesWithTieApps(t *testing.T) {
	inProject(t, map[string]string{
		TieFileName: tieJSON,
		FileName:    `{"scopes": ["api", "auth"], "android": {"tag": "Notes{Scope}"}}`,
	})
	c, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	notes, err := c.App("notes")
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Subsystem(notes); got != "com.example.notes" {
		t.Errorf("subsystem %q", got)
	}
	if len(c.ScopeSet) != 2 || c.TagFor()("api") != "NotesApi" {
		t.Errorf("saw.json's scopes still apply: %v", c.ScopeSet)
	}
}

func TestTieIOSOnly(t *testing.T) {
	inProject(t, map[string]string{TieFileName: `{"version": 1, "apps": {"notes": {"ios": {"id": "com.example.notes", "path": "ios"}}}}`})
	c, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	app, err := c.App("") // the only app
	if err != nil {
		t.Fatal(err)
	}
	if app.Name != "notes" || app.IOS != "com.example.notes" || app.Android != "" || app.IOSBuilds != nil {
		t.Errorf("got %+v", app)
	}
}

func TestTieBroken(t *testing.T) {
	inProject(t, map[string]string{TieFileName: `{"apps": `})
	if _, err := Load(""); err == nil || !strings.Contains(err.Error(), TieFileName) {
		t.Errorf("want an error naming tie.json, got %v", err)
	}
}
