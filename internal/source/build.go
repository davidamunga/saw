package source

import (
	"context"
	"fmt"
	"strings"

	"github.com/davidamunga/saw/internal/config"
	"github.com/davidamunga/saw/internal/device"
	"github.com/davidamunga/saw/internal/run"
)

// PickBuild chooses which build of the app to follow on dev, when tie.json gives it builds with
// their own ids (com.example.notes and com.example.notes.debug, say). It is the one installed on
// dev: the plain id when that is installed, else the only installed build. Several installed
// builds, or none, is an error that names them, since saw would only be guessing.
// Installed rather than running, because saw follows an app from before it starts.
// build is the chosen build's name, or "" for the plain id.
func PickBuild(ctx context.Context, dev device.Device, app config.App) (picked config.App, build string, err error) {
	id, builds := app.Android, app.AndroidBuilds
	if dev.Platform == "ios" {
		id, builds = app.IOS, app.IOSBuilds
	}
	if id == "" || len(builds) == 0 {
		return app, "", nil
	}
	if ok, err := installed(ctx, dev, id); err != nil || ok {
		return app, "", err
	}
	var found []config.Build
	tried := []string{id}
	for _, b := range builds {
		tried = append(tried, b.ID)
		ok, err := installed(ctx, dev, b.ID)
		if err != nil {
			return app, "", err
		}
		if ok {
			found = append(found, b)
		}
	}
	switch len(found) {
	case 0:
		return app, "", fmt.Errorf("%s is not installed on %s (tried %s)", app.Name, dev, strings.Join(tried, ", "))
	case 1:
		if dev.Platform == "ios" {
			app.IOS = found[0].ID
		} else {
			app.Android = found[0].ID
		}
		return app, found[0].Name, nil
	}
	ids := make([]string, len(found))
	for i, b := range found {
		ids[i] = b.ID
	}
	return app, "", fmt.Errorf("several builds of %s are installed on %s: pass --app with one of %s", app.Name, dev, strings.Join(ids, ", "))
}

// installed reports whether the app with this package or bundle id is installed on dev.
func installed(ctx context.Context, dev device.Device, id string) (bool, error) {
	switch {
	case dev.Platform == "android":
		out, err := run.Output(ctx, "adb", "-s", dev.ID, "shell", "pm", "list", "packages", id)
		if err != nil {
			return false, err
		}
		for _, line := range strings.Split(out, "\n") { // pm matches substrings
			if strings.TrimSpace(line) == "package:"+id {
				return true, nil
			}
		}
		return false, nil
	case dev.Kind == "simulator":
		out, err := run.Output(ctx, "xcrun", "simctl", "appinfo", dev.ID, id)
		return err == nil && simExecutable(out) != "", nil
	default:
		out, err := run.Output(ctx, "pymobiledevice3", "apps", "query", "--udid", dev.ID, id)
		if err != nil {
			return false, err
		}
		return deviceExecutable([]byte(out), id) != "", nil
	}
}
