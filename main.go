package main

import (
	"context"
	"log"
	"net/http"
	"net/url"
	"runtime"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/k1LoW/donegroup"
	mo "github.com/k1LoW/mo/desktop"
)

var openDialog = mygo.Dialog.Open
var extensions = []string{"md", "markdown", "mdown", "mkd", "mkdn", "mdx"}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, cancel := donegroup.WithCancel(context.Background())
	state := mo.NewState(ctx)
	defer func() {
		state.CloseAllSubscribers()
		cancel()
		if err := donegroup.WaitWithTimeout(ctx, 3*time.Second); err != nil {
			log.Print(err)
		}
	}()
	app := &viewer{ctx: ctx, state: state}
	pick := func(folder bool) {
		go mygo.RunOnMain(func() { app.pick(folder) })
	}
	if err := mygo.Protocol.Handle("mygo", handler(state, pick)); err != nil {
		return err
	}
	mygo.App.SetName("mymo")
	mygo.App.SetOpenFileExtensions(extensions...)
	mygo.App.OnOpenFile(func(path string) { app.open([]string{path}) })
	mygo.App.WhenReady(app.ready)
	return mygo.App.Run()
}

type viewer struct {
	ctx     context.Context
	opening bool
	state   *mo.State
	win     *mygo.Window
	pending []string
}

func (v *viewer) ready() {
	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu},
		{Label: "File", Submenu: []*mygo.MenuItem{
			{Label: "Open Files…", Accelerator: "CmdOrCtrl+O", Click: func(*mygo.MenuItem, *mygo.Window) { v.pick(false) }},
			{Label: "Open Folders…", Accelerator: "CmdOrCtrl+Shift+O", Click: func(*mygo.MenuItem, *mygo.Window) { v.pick(true) }},
			mygo.Separator(), {Role: mygo.RoleClose},
		}},
		{Role: mygo.RoleEditMenu},
		{Label: "View", Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleReload}, mygo.Separator(), {Role: mygo.RoleResetZoom}, {Role: mygo.RoleZoomIn}, {Role: mygo.RoleZoomOut},
			mygo.Separator(), {Role: mygo.RoleToggleFullScreen},
		}},
		{Role: mygo.RoleWindowMenu},
		v.helpMenu(),
	}))
	v.win = mygo.NewWindow(mygo.WindowOptions{
		Title: "mymo", URL: "/", Width: 1100, Height: 780, StateKey: "viewer",
		Page: mygo.PageOptions{Untrusted: true},
	})
	v.win.OnFileDrop(func(e *mygo.FileDropEvent) { v.open(e.Paths) })
	p := v.win.Page()
	p.OnPageTitleUpdated(func(e *mygo.TitleEvent) {
		e.PreventDefault()
		if e.Title == "mo" {
			v.win.SetTitle("mymo")
			return
		}
		v.win.SetTitle(strings.TrimSuffix(e.Title, " | mo") + " — mymo")
	})
	p.OnWillNavigate(func(e *mygo.NavigateEvent) {
		if !internalPage(e.URL) {
			e.PreventDefault()
			if e.UserInitiated {
				external(e.URL)
			}
		}
	})
	p.SetWindowOpenHandler(func(r mygo.WindowOpenRequest) *mygo.WindowOptions {
		if r.UserInitiated {
			if internalPage(r.URL) {
				go p.LoadURL(r.URL)
			} else {
				external(r.URL)
			}
		}
		return nil
	})
	v.open(nil)
}

func internalPage(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "mygo" && u.Host == "localhost" && !strings.HasPrefix(u.Path, "/_/")
}

func external(raw string) {
	if u, err := url.Parse(raw); err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != "" {
		go mygo.Shell.OpenExternal(raw)
	}
}

func pickerOptions(win *mygo.Window, folder bool) mygo.OpenDialogOptions {
	opts := mygo.OpenDialogOptions{Parent: win, Directory: folder, Multiple: true}
	if folder {
		opts.Title = "Open Folders"
		opts.Message = "Open Markdown files in the selected folders and their subfolders."
	} else {
		opts.Title = "Open Markdown Files"
		opts.Message = "Select one or more Markdown files."
		opts.Filters = []mygo.FileFilter{{Name: "Markdown", Extensions: extensions}}
	}
	return opts
}

func (v *viewer) pick(folder bool) {
	paths, err := openDialog(pickerOptions(v.win, folder))
	if err != nil {
		mygo.Dialog.Error("Could not open selection", err.Error())
		return
	}
	v.open(paths)
}

// Queue native events on the UI thread and scan one selection at a time
// in the background. Open events can arrive before the window is ready.
func (v *viewer) open(paths []string) {
	v.pending = append(v.pending, paths...)
	if v.win == nil || v.opening || len(v.pending) == 0 {
		return
	}
	batch := v.pending
	v.pending = nil
	v.opening = true
	donegroup.Go(v.ctx, func() error {
		id, err := openPaths(v.ctx, v.state, batch)
		mygo.RunOnMain(func() {
			if id != "" {
				v.show(id)
			}
			if err != nil {
				mygo.Dialog.Error("Could not open all items", err.Error())
			}
			v.opening = false
			v.open(nil)
		})
		return nil
	})
}

func (v *viewer) show(id string) {
	if err := v.win.Page().LoadURL("/?file=" + url.QueryEscape(id)); err != nil {
		log.Print(err)
	}
	if v.win.IsMinimized() {
		v.win.Restore()
	}
	v.win.Show()
	v.win.Focus()
}

// Only expose the API used by the viewer. File registration goes through
// native open events or mo's relative link handler.
func handler(state *mo.State, pick func(bool)) http.Handler {
	h := mo.NewHandler(state)
	routes := http.NewServeMux()
	for _, pattern := range []string{
		"GET /", "POST /_/api/groups/{group}/files/open",
		"DELETE /_/api/groups/{group}/files/{id}",
		"PUT /_/api/groups/{group}/reorder", "PUT /_/api/groups/{group}/files/{id}/group",
	} {
		routes.Handle(pattern, h)
	}
	routes.HandleFunc("POST /mymo/open", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
		pick(false)
	})
	routes.HandleFunc("POST /mymo/open-folder", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
		pick(true)
	})
	protected := http.NewCrossOriginProtection().Handler(routes)
	if runtime.GOOS == "windows" {
		routes.HandleFunc("GET /mymo/revisions", revisions(state))
		return webView2(protected)
	}
	return protected
}
