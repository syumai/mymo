package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/k1LoW/mo/version"
)

const upstreamURL = "https://github.com/k1LoW/mo"

func (v *viewer) helpMenu() *mygo.MenuItem {
	return &mygo.MenuItem{Label: "Help", Submenu: []*mygo.MenuItem{
		{Label: "About mymo and mo…", Click: func(*mygo.MenuItem, *mygo.Window) { v.about() }},
		{Label: "Visit k1LoW/mo on GitHub", Click: func(*mygo.MenuItem, *mygo.Window) { external(upstreamURL) }},
		{Label: "Licenses and acknowledgments", Click: func(*mygo.MenuItem, *mygo.Window) { showLicenses() }},
	}}
}

func (v *viewer) about() {
	result, err := mygo.Dialog.Message(mygo.MessageOptions{
		Parent: v.win, Type: mygo.MessageInfo, Title: "About mymo",
		Message: fmt.Sprintf("mymo %s  ·  Powered by mo %s", mygo.App.Version(), version.Version),
		Detail:  "The Markdown viewer, search, live preview and original logo are the work of Ken'ichiro Oyama (k1LoW) and the mo project. Thank you to everyone who makes mo possible.\n\n" + upstreamURL + "\n\nmymo is an independent desktop wrapper built with MyGo. Both mo and mymo are MIT licensed.",
		Buttons: []string{"OK", "Visit k1LoW/mo", "Licenses"}, CancelButton: 0,
	})
	if err != nil {
		mygo.Dialog.Error("About mymo", err.Error())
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
		mygo.Dialog.Error("Could not open licenses", err.Error())
	}
}
