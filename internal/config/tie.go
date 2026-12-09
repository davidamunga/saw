package config

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

// TieFileName is the file tie (github.com/davidamunga/tie) keeps a project's shared app ids in.
const TieFileName = "tie.json"

// tieFile is the part of tie.json saw reads: each app's ids. Every other key is ignored.
type tieFile struct {
	Apps map[string]struct {
		IOS *struct {
			ID             string `json:"id"`
			Configurations map[string]struct {
				IDSuffix string `json:"idSuffix"`
			} `json:"configurations"`
		} `json:"ios"`
		Android *struct {
			ID         string `json:"id"`
			BuildTypes map[string]struct {
				IDSuffix string `json:"idSuffix"`
			} `json:"buildTypes"`
		} `json:"android"`
	} `json:"apps"`
}

// loadTie reads the apps in tie.json at path.
func loadTie(path string) (map[string]App, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var f tieFile
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	apps := map[string]App{}
	for name, t := range f.Apps {
		app := App{Name: name}
		if t.IOS != nil && t.IOS.ID != "" {
			app.IOS = t.IOS.ID
			for cfg, c := range t.IOS.Configurations {
				if c.IDSuffix != "" {
					app.IOSBuilds = append(app.IOSBuilds, Build{Name: cfg, ID: t.IOS.ID + c.IDSuffix})
				}
			}
			sortBuilds(app.IOSBuilds)
		}
		if t.Android != nil && t.Android.ID != "" {
			app.Android = t.Android.ID
			for bt, b := range t.Android.BuildTypes {
				if b.IDSuffix != "" {
					app.AndroidBuilds = append(app.AndroidBuilds, Build{Name: bt, ID: t.Android.ID + b.IDSuffix})
				}
			}
			sortBuilds(app.AndroidBuilds)
		}
		if app.Android == "" && app.IOS == "" {
			continue // nothing saw can stream, e.g. an app tie only writes icons for
		}
		apps[name] = app
	}
	return apps, nil
}

func sortBuilds(b []Build) {
	sort.Slice(b, func(i, j int) bool { return b[i].Name < b[j].Name })
}
