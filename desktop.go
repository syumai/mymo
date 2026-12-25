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
	"github.com/egoist/mygo/ui"
	"github.com/k1LoW/donegroup"
	mo "github.com/k1LoW/mo/desktop"
	"github.com/syumai/mymo/locales"
)

// Each window has its own mo server state. Following a link, opening a
// folder or closing a document must not change another window's selection.
type desktop struct {
	ctx     context.Context
	viewers sync.Map // *mygo.Window -> *viewer, also read by protocol requests
}

func run() error {
	ctx, cancel := donegroup.WithCancel(context.Background())
	app := &desktop{ctx: ctx}
	defer func() {
		cancel()
		app.viewers.Range(func(_, value any) bool {
			value.(*viewer).state.CloseAllSubscribers()
			return true
		})
		if err := donegroup.WaitWithTimeout(ctx, 3*time.Second); err != nil {
			log.Print(err)
		}
	}()
	if err := mygo.Protocol.Handle("mygo", app); err != nil {
		return err
	}
	mygo.App.SetName("mymo")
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
		v := app.newWindow("/", "")
		v.open(pending)
		pending = nil
		mygo.App.OnLocaleChanged(func(string) {
			app.menu()
			for _, w := range mygo.Windows() {
				w.Page().Reload()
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
	if w == nil {
		if windows := mygo.Windows(); len(windows) > 0 {
			w = windows[0]
		}
	}
	value, _ := app.viewers.Load(w)
	v, _ := value.(*viewer)
	return v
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
		{Role: mygo.RoleAppMenu},
		{Label: locales.File(), Submenu: []*mygo.MenuItem{
			{Label: locales.NewWindow(), Accelerator: "CmdOrCtrl+N", Click: func(*mygo.MenuItem, *mygo.Window) { app.newWindow("/", "") }},
			{Label: locales.OpenFiles(), Accelerator: "CmdOrCtrl+O", Click: pick(false)},
			{Label: locales.OpenFolders(), Accelerator: "CmdOrCtrl+Shift+O", Click: pick(true)},
			mygo.Separator(), {Role: mygo.RoleClose},
		}},
		{Role: mygo.RoleEditMenu},
		{Label: locales.View(), Submenu: []*mygo.MenuItem{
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

func (app *desktop) newWindow(raw, seed string) *viewer {
	ctx, cancel := context.WithCancel(app.ctx)
	v := &viewer{ctx: ctx, state: mo.NewState(ctx)}
	if seed != "" {
		if _, err := add(v.state, seed); err != nil {
			log.Print(err)
			raw = "/"
		}
	}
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
		v.state.CloseAllSubscribers()
	})
	v.bind(app)
	if err := v.win.Page().LoadURL(raw); err != nil {
		log.Print(err)
	}
	return v
}

// Carry only a file already registered by mo. For relative Markdown links
// mo resolves the "open" argument against that file in the new window.
func (v *viewer) windowSeed(raw string) (string, bool) {
	u, err := url.Parse(raw)
	if err != nil || !internalPage(raw) {
		return "", false
	}
	q := u.Query()
	id := q.Get("file")
	if q.Get("open") != "" {
		id = q.Get("from")
	}
	if q.Get("open") != "" && q.Get("file") != "" {
		return "", false
	}
	if id == "" {
		return "", u.Path == "/" && u.RawQuery == ""
	}
	group := strings.Trim(u.Path, "/")
	if group == "" {
		group = mo.DefaultGroup
	}
	f := v.state.FindFile(id, group)
	if f == nil || f.Path == "" {
		return "", false
	}
	return f.Path, true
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
