package main

import (
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/plugins/updater/native"

	"github.com/syumai/mymo/locales"
)

func (app *desktop) setupUpdates() {
	// Keep privileged update controls outside the Markdown WebViews.
	mygo.Use(native.New(updater.Options{DisableAutomaticChecks: true}))
	updater.OnInstalled(func() {
		// Capture the windows at quit, since the user can defer restarting.
		mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { app.saveForUpdate() })
	})
}

func askUpdatePreference(win *mygo.Window) {
	if !mygo.Updater.Enabled() {
		return
	}
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return
	}
	if _, err := os.Stat(filepath.Join(dir, "updater.json")); !errors.Is(err, os.ErrNotExist) {
		return
	}
	win.OnReadyToShow(func() {
		go mygo.RunOnMain(func() {
			if !win.IsDestroyed() {
				updatePreferences(win)
			}
		})
	})
}

// Only a native user gesture can opt in, including when opened from Settings.
func updatePreferences(win *mygo.Window) {
	if !mygo.Updater.Enabled() {
		updater.CheckForUpdates() // MyGo explains developer and system installs.
		return
	}
	buttons := []string{locales.ManualUpdates(), locales.NotifyUpdates(), locales.InstallUpdates(), locales.Cancel()}
	mode := 0
	if updater.AutomaticChecks() {
		mode = 1
		if updater.AutomaticDownloads() {
			mode = 2
		}
	}
	buttons[mode] = "✓ " + buttons[mode]
	result, err := mygo.Dialog.Message(mygo.MessageOptions{
		Parent: win, Title: locales.UpdateSettings(), Message: locales.UpdatePrompt(),
		Detail: locales.UpdateDetail(), Buttons: buttons, DefaultButton: mode, CancelButton: 3,
	})
	if err == nil && result.Button >= 0 && result.Button < 3 {
		updater.SetAutomaticDownloads(result.Button == 2)
		updater.SetAutomaticChecks(result.Button != 0)
	}
}

type updateSession struct {
	Version string
	Files   map[string][]string
	Windows []windowSelection
}

type windowSelection struct {
	Group string
	File  string
}

func (app *desktop) saveForUpdate() {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return
	}
	session := updateSession{Version: mygo.App.Version(), Files: make(map[string][]string)}
	for _, group := range app.state.Groups() {
		for _, file := range group.Files {
			if file.Path != "" {
				session.Files[group.Name] = append(session.Files[group.Name], file.Path)
			}
		}
	}
	for _, win := range mygo.Windows() {
		if _, ok := app.viewers.Load(win); !ok {
			continue
		}
		u, err := url.Parse(win.Page().URL())
		if err == nil {
			session.Windows = append(session.Windows, windowSelection{windowGroup(win), u.Query().Get("file")})
		}
	}
	if len(session.Windows) == 0 || len(session.Files) == 0 {
		return
	}
	data, err := json.Marshal(session)
	if err == nil {
		_ = os.WriteFile(filepath.Join(dir, "update-session.json"), data, 0600)
	}
}

func (app *desktop) restoreAfterUpdate() *viewer {
	if mygo.IsDev() {
		return nil
	}
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return nil
	}
	path := filepath.Join(dir, "update-session.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	_ = os.Remove(path)
	var session updateSession
	if json.Unmarshal(data, &session) != nil || session.Version == mygo.App.Version() {
		return nil
	}
	// Replay only local documents. Never load a URL from the saved session.
	for group, files := range session.Files {
		if _, valid := parseGroup("/g/" + group); !valid {
			continue
		}
		for _, file := range files {
			if validDocument(file) {
				_, _ = add(app.state, group, file)
			}
		}
	}
	var first *viewer
	for _, win := range session.Windows {
		target := groupPath(win.Group)
		if _, valid := parseGroup("/g/" + win.Group); !valid {
			continue
		}
		if win.File != "" && app.state.FindFile(win.File, win.Group) != nil {
			target += "?file=" + url.QueryEscape(win.File)
		}
		v := app.newWindow(target)
		if first == nil {
			first = v
		}
	}
	return first
}

func validDocument(path string) bool {
	if !filepath.IsAbs(path) || !markdown(path) {
		return false
	}
	fi, err := os.Stat(path)
	return err == nil && fi.Mode().IsRegular()
}
