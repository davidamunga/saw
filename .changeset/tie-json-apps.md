---
saw: minor
---

`--app` takes the app names in [tie](https://github.com/davidamunga/tie)'s `tie.json` when `saw.json` lists no apps, so `saw stream --app notes` works in a repository that uses tie with no `saw.json`. When tie gives a build its own id (`com.example.notes.debug`), saw follows the build installed on each device: the plain id if it is there, else the only suffixed build. If several builds are installed, saw names them and asks for `--app <id>`. `saw doctor` says which build it would follow.
