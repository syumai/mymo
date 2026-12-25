package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/k1LoW/donegroup"
	mo "github.com/k1LoW/mo/desktop"
)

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
	app := &viewer{state: state}
	if err := mygo.Protocol.Handle("mygo", handler(state, app.pick)); err != nil {
		return err
	}
	mygo.App.SetName("mymo")
	mygo.App.SetOpenFileExtensions(extensions...)
	mygo.App.OnOpenFile(func(path string) { app.open([]string{path}) })
	mygo.App.WhenReady(app.ready)
	return mygo.App.Run()
}

type viewer struct {
	state   *mo.State
	win     *mygo.Window
	pending []string
}

func (v *viewer) ready() {
	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu},
		{Label: "File", Submenu: []*mygo.MenuItem{
			{Label: "Open…", Accelerator: "CmdOrCtrl+O", Click: func(*mygo.MenuItem, *mygo.Window) { v.pick() }},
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
	v.open(v.pending)
	v.pending = nil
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

func (v *viewer) pick() {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent: v.win, Title: "Open Markdown", Multiple: true,
		Filters: []mygo.FileFilter{{Name: "Markdown", Extensions: extensions}},
	})
	if err != nil {
		mygo.Dialog.Error("Could not open file", err.Error())
		return
	}
	v.open(paths)
}

func (v *viewer) open(paths []string) {
	if v.win == nil {
		v.pending = append(v.pending, paths...)
		return
	}
	var id string
	for _, path := range paths {
		next, err := add(v.state, path)
		if err != nil {
			mygo.Dialog.Error("Could not open "+filepath.Base(path), err.Error())
			continue
		}
		id = next
	}
	if id != "" {
		if err := v.win.Page().LoadURL("/?file=" + url.QueryEscape(id)); err != nil {
			log.Print(err)
		}
		if v.win.IsMinimized() {
			v.win.Restore()
		}
		v.win.Show()
		v.win.Focus()
	}
}

func add(state *mo.State, path string) (string, error) {
	if !slices.Contains(extensions, strings.TrimPrefix(strings.ToLower(filepath.Ext(path)), ".")) {
		return "", errors.New("Choose a Markdown file.")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	// mo supports watching files before they exist. A desktop open should fail immediately.
	if _, err := os.Stat(abs); err != nil {
		return "", err
	}
	f, err := state.AddFile(abs, mo.DefaultGroup)
	if err != nil {
		return "", err
	}
	return f.ID, nil
}

// Only expose the API used by the viewer. File registration goes through
// native open events or mo's relative link handler.
func handler(state *mo.State, pick func()) http.Handler {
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
		go mygo.RunOnMain(pick)
	})
	protected := http.NewCrossOriginProtection().Handler(routes)
	if runtime.GOOS == "windows" {
		routes.HandleFunc("GET /mymo/revisions", revisions(state))
		return webView2(protected)
	}
	return protected
}
