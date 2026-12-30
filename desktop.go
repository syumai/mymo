package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/ui"
	"github.com/k1LoW/donegroup"
	mo "github.com/k1LoW/mo/desktop"
	"github.com/syumai/mymo/locales"
)

// One file list and watcher per application. Each WebView keeps its own
// selection, scroll position and navigation history.
type desktop struct {
	ctx     context.Context
	state   *mo.State
	viewers sync.Map // *mygo.Window -> *viewer, also read by protocol requests
}

func (app *desktop) run() error {
	ctx, cancel := donegroup.WithCancel(context.Background())
	app.ctx = ctx
	app.state = mo.NewState(ctx)
	defer func() {
		cancel()
		app.state.CloseAllSubscribers()
		if err := donegroup.WaitWithTimeout(ctx, 3*time.Second); err != nil {
			log.Print(err)
		}
	}()
	if err := mygo.Protocol.Handle("mygo", app); err != nil {
		return err
	}
	mygo.App.SetName("mymo")
	app.setupUpdates()
	mygo.App.SetOpenFileExtensions(extensions...)
	var pending []string
	mygo.App.OnOpenFile(func(path string) {
		if v := app.active(mygo.FocusedWindow()); v != nil {
			v.open([]string{path})
		} else {
			pending = append(pending, path)
		}
	})
	mygo.App.WhenReady(func() {
		app.menu()
		v := app.restoreAfterUpdate()
		if v == nil {
			v = app.newWindow("/")
		}
		askUpdatePreference(v.win)
		v.open(pending)
		pending = nil
		mygo.App.OnLocaleChanged(func(string) {
			app.menu()
			for _, w := range mygo.Windows() {
				if _, ok := app.viewers.Load(w); ok {
					w.Page().Reload()
				}
			}
		})
	})
	return mygo.App.Run()
}

func (app *desktop) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	v, ok := app.viewers.Load(mygo.CallerWindow(r.Context()))
	if !ok {
		http.NotFound(w, r)
		return
	}
	v.(*viewer).handler.ServeHTTP(w, r)
}

func (app *desktop) active(w *mygo.Window) *viewer {
	if v, ok := app.viewers.Load(w); ok {
		return v.(*viewer)
	}
	for _, win := range mygo.Windows() {
		if v, ok := app.viewers.Load(win); ok {
			return v.(*viewer)
		}
	}
	return nil
}

func (app *desktop) menu() {
	pick := func(folder bool) func(*mygo.MenuItem, *mygo.Window) {
		return func(_ *mygo.MenuItem, w *mygo.Window) {
			if v := app.active(w); v != nil {
				v.pick(folder)
			}
		}
	}
	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu, Submenu: []*mygo.MenuItem{
			aboutItem(), updater.MenuItem(), mygo.Separator(), {Role: mygo.RoleServices},
			mygo.Separator(), {Role: mygo.RoleHide}, {Role: mygo.RoleHideOthers}, {Role: mygo.RoleUnhide},
			mygo.Separator(), {Role: mygo.RoleQuit},
		}},
		{Label: locales.File(), Submenu: []*mygo.MenuItem{
			{Label: locales.NewWindow(), Accelerator: "CmdOrCtrl+N", Click: func(_ *mygo.MenuItem, w *mygo.Window) { app.duplicate(w) }},
			{Label: locales.OpenFiles(), Accelerator: "CmdOrCtrl+O", Click: pick(false)},
			{Label: locales.OpenFolders(), Accelerator: "CmdOrCtrl+Shift+O", Click: pick(true)},
			mygo.Separator(), {Role: mygo.RoleClose},
		}},
		{Role: mygo.RoleEditMenu},
		{Label: locales.View(), Submenu: []*mygo.MenuItem{
			{Label: locales.FindPage(), Accelerator: "CmdOrCtrl+F", Click: func(_ *mygo.MenuItem, w *mygo.Window) {
				if v := app.active(w); v != nil {
					go v.win.Page().Eval("window.dispatchEvent(new Event('mymo-find'))")
				}
			}},
			{Label: locales.Settings(), Accelerator: "CmdOrCtrl+,", Click: func(_ *mygo.MenuItem, w *mygo.Window) {
				if v := app.active(w); v != nil {
					go v.win.Page().Eval("document.getElementById('mymo-preferences')?.click()")
				}
			}},
			mygo.Separator(), {Role: mygo.RoleReload}, mygo.Separator(), {Role: mygo.RoleResetZoom}, {Role: mygo.RoleZoomIn}, {Role: mygo.RoleZoomOut},
			mygo.Separator(), {Role: mygo.RoleToggleFullScreen},
		}},
		{Role: mygo.RoleWindowMenu},
		helpMenu(),
	}))
}

func (app *desktop) duplicate(w *mygo.Window) *viewer {
	if v := app.active(w); v != nil {
		if raw := v.win.Page().URL(); v.canOpenWindow(raw) {
			return app.newWindow(raw)
		}
	}
	return app.newWindow("/")
}

func (app *desktop) newWindow(raw string) *viewer {
	ctx, cancel := context.WithCancel(app.ctx)
	v := &viewer{ctx: ctx, state: app.state}
	opts := mygo.WindowOptions{Title: "mymo", Width: 1100, Height: 780, Page: mygo.PageOptions{Untrusted: true}}
	if len(mygo.Windows()) == 0 {
		opts.StateKey = "viewer"
	}
	v.win = mygo.NewWindow(opts)
	v.handler = handler(v.state, func(folder bool) {
		go mygo.RunOnMain(func() {
			if !v.win.IsDestroyed() {
				v.pick(folder)
			}
		})
	})
	app.viewers.Store(v.win, v)
	v.win.OnClosed(func() {
		app.viewers.Delete(v.win)
		cancel()
	})
	v.bind(app)
	if err := v.win.Page().LoadURL(raw); err != nil {
		log.Print(err)
	}
	return v
}

// The desktop path namespace keeps group names distinct from mo assets.
func groupPath(name string) string {
	if name == mo.DefaultGroup || name == "" {
		return "/"
	}
	return "/g/" + url.PathEscape(name)
}

func parseGroup(path string) (string, bool) {
	if path == "/" || path == "" {
		return mo.DefaultGroup, true
	}
	name, ok := strings.CutPrefix(path, "/g/")
	if !ok || name == "" || strings.Contains(name, "/") {
		return "", false
	}
	group, err := mo.ResolveGroupName(name)
	return group, err == nil
}

func windowGroup(win *mygo.Window) string {
	if u, err := url.Parse(win.Page().URL()); err == nil {
		if name, valid := parseGroup(u.Path); valid {
			return name
		}
	}
	return mo.DefaultGroup
}

// Direct and relative links must refer to a file already registered by mo.
func (v *viewer) canOpenWindow(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || !internalPage(raw) {
		return false
	}
	q := u.Query()
	id := q.Get("file")
	if q.Get("open") != "" {
		id = q.Get("from")
	}
	if q.Get("open") != "" && q.Get("file") != "" {
		return false
	}
	group, valid := parseGroup(u.Path)
	if !valid {
		return false
	}
	if id == "" {
		return u.RawQuery == ""
	}
	f := v.state.FindFile(id, group)
	return f != nil && f.Path != ""
}

func preferences(routes *http.ServeMux) {
	routes.HandleFunc("GET /mymo/locale", func(w http.ResponseWriter, r *http.Request) {
		choice := mygo.App.ChosenLocale()
		if choice == "" {
			choice = "system"
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"locale": mygo.App.Locale(), "choice": choice})
	})
	routes.HandleFunc("POST /mymo/locale/{choice}", func(w http.ResponseWriter, r *http.Request) {
		choice := r.PathValue("choice")
		switch choice {
		case "system":
			choice = ""
		case "en", "ja":
		default:
			http.Error(w, "Unsupported language", http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		mygo.App.SetLocale(choice)
	})
	routes.HandleFunc("GET /mymo/fonts", func(w http.ResponseWriter, r *http.Request) {
		names := []string{}
		for _, f := range ui.FontFamilies() {
			names = append(names, f.Name)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(names)
	})
}
