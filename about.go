package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/k1LoW/mo/version"
	"github.com/syumai/mymo/locales"
)

const upstreamURL = "https://github.com/k1LoW/mo"

func helpMenu() *mygo.MenuItem {
	return &mygo.MenuItem{Label: locales.Help(), Submenu: []*mygo.MenuItem{
		{Label: locales.AboutMenu(), Click: func(_ *mygo.MenuItem, w *mygo.Window) { about(w) }},
		updater.MenuItem(),
		{Label: locales.Visit(), Click: func(*mygo.MenuItem, *mygo.Window) { external(upstreamURL) }},
		{Label: locales.CreditsMenu(), Click: func(*mygo.MenuItem, *mygo.Window) { showLicenses() }},
	}}
}

func about(w *mygo.Window) {
	result, err := mygo.Dialog.Message(mygo.MessageOptions{
		Parent: w, Type: mygo.MessageInfo, Title: locales.AboutTitle(),
		Message: fmt.Sprintf("mymo %s  ·  Powered by mo %s", mygo.App.Version(), version.Version),
		Detail:  locales.Credits() + "\n\n" + upstreamURL + "\n\n" + locales.License(),
		Buttons: []string{"OK", locales.VisitButton(), locales.Licenses()}, CancelButton: 0,
	})
	if err != nil {
		mygo.Dialog.Error(locales.AboutTitle(), err.Error())
		return
	}
	switch result.Button {
	case 1:
		external(upstreamURL)
	case 2:
		showLicenses()
	}
}

func showLicenses() {
	root, err := mygo.App.Path(mygo.PathResources)
	if err == nil {
		dir := filepath.Join(root, "notices")
		if _, statErr := os.Stat(dir); os.IsNotExist(statErr) {
			dir = filepath.Join(filepath.Dir(root), ".build", "notices")
		}
		err = mygo.Shell.OpenPath(dir)
	}
	if err != nil {
		mygo.Dialog.Error(locales.LicenseError(), err.Error())
	}
}
