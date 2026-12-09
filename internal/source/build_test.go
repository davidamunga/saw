package source

import (
	"context"
	"strings"
	"testing"

	"github.com/davidamunga/saw/internal/config"
	"github.com/davidamunga/saw/internal/runtest"
)

// pixel and sim are in stream_test.go.
var notes = config.App{Name: "notes", Android: "com.example.notes", IOS: "com.example.notes",
	AndroidBuilds: []config.Build{{Name: "debug", ID: "com.example.notes.debug"}, {Name: "staging", ID: "com.example.notes.staging"}},
	IOSBuilds:     []config.Build{{Name: "Debug", ID: "com.example.notes.debug"}}}

func pm(id string, installed bool) runtest.Rule {
	r := runtest.Rule{Cmd: "adb -s S1 shell pm list packages " + id, Stdout: "\n"}
	if installed {
		r.Stdout = "package:" + id + "\n"
	}
	return r
}

func TestPickBuild(t *testing.T) {
	ctx := context.Background()
	t.Run("plain id installed", func(t *testing.T) {
		runtest.Install(t, runtest.Rule{Cmd: "adb -s S1 shell pm list packages com.example.notes",
			Stdout: "package:com.example.notes.debug\npackage:com.example.notes\n"})
		app, build, err := PickBuild(ctx, pixel, notes)
		if err != nil || build != "" || app.Android != "com.example.notes" {
			t.Errorf("got %q %q %v", app.Android, build, err)
		}
	})
	t.Run("only the debug build", func(t *testing.T) {
		runtest.Install(t, pm("com.example.notes.debug", true), pm("com.example.notes.staging", false), pm("com.example.notes", false))
		app, build, err := PickBuild(ctx, pixel, notes)
		if err != nil || build != "debug" || app.Android != "com.example.notes.debug" || app.IOS != "com.example.notes" {
			t.Errorf("got %+v %q %v", app, build, err)
		}
	})
	t.Run("two builds", func(t *testing.T) {
		runtest.Install(t, pm("com.example.notes.debug", true), pm("com.example.notes.staging", true), pm("com.example.notes", false))
		_, _, err := PickBuild(ctx, pixel, notes)
		if err == nil || !strings.Contains(err.Error(), "com.example.notes.debug, com.example.notes.staging") {
			t.Errorf("want an error naming both, got %v", err)
		}
	})
	t.Run("none", func(t *testing.T) {
		runtest.Install(t, pm("com.example.notes.debug", false), pm("com.example.notes.staging", false), pm("com.example.notes", false))
		_, _, err := PickBuild(ctx, pixel, notes)
		if err == nil || !strings.Contains(err.Error(), "tried com.example.notes, com.example.notes.debug, com.example.notes.staging") {
			t.Errorf("want an error naming the ids tried, got %v", err)
		}
	})
	t.Run("simulator debug build", func(t *testing.T) {
		runtest.Install(t,
			runtest.Rule{Cmd: "xcrun simctl appinfo SIM-1 com.example.notes.debug", Stdout: `{ CFBundleExecutable = Notes; }`},
			runtest.Rule{Cmd: "xcrun simctl appinfo SIM-1 com.example.notes", Exit: 1})
		app, build, err := PickBuild(ctx, sim, notes)
		if err != nil || build != "Debug" || app.IOS != "com.example.notes.debug" {
			t.Errorf("got %+v %q %v", app, build, err)
		}
	})
	t.Run("no builds: no device calls", func(t *testing.T) {
		runtest.Install(t) // any command fails
		plain := config.App{Name: "main", Android: "com.example.app"}
		if app, build, err := PickBuild(ctx, pixel, plain); err != nil || build != "" || app.Android != "com.example.app" {
			t.Errorf("got %+v %q %v", app, build, err)
		}
	})
}
