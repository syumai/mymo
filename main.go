package main

import (
	"context"
	"log"
	"net/http"
	"net/url"
	"runtime"
	"strings"

	"github.com/egoist/mygo"
	"github.com/k1LoW/donegroup"
	mo "github.com/k1LoW/mo/desktop"
	"github.com/syumai/mymo/locales"
)

var app desktop
var openDialog = mygo.Dialog.Open
var extensions = []string{"md", "markdown", "mdown", "mkd", "mkdn", "mdx"}

func main() {
	if err := app.run(); err != nil {
		log.Fatal(err)
	}
}

type viewer struct {
	handler http.Handler
	ctx     context.Context
	opening bool
	state   *mo.State
	win     *mygo.Window
	pending []openBatch
}

func (v *viewer) bind(app *desktop) {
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
				if v.canOpenWindow(r.URL) {
					go mygo.RunOnMain(func() { app.newWindow(r.URL) })
				}
			} else {
				external(r.URL)
			}
		}
		return nil
	})
}

func internalPage(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "mygo" && u.Host == "localhost" && !strings.HasPrefix(u.Path, "/_/") && !strings.HasPrefix(u.Path, "/mymo/")
}

func external(raw string) {
	if u, err := url.Parse(raw); err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != "" {
		go mygo.Shell.OpenExternal(raw)
	}
}

func pickerOptions(win *mygo.Window, folder bool) mygo.OpenDialogOptions {
	opts := mygo.OpenDialogOptions{Parent: win, Directory: folder, Multiple: true}
	if folder {
		opts.Title = locales.OpenFolders()
		opts.Message = locales.ChooseFolders()
	} else {
		opts.Title = locales.OpenFiles()
		opts.Message = locales.ChooseFiles()
		opts.Filters = []mygo.FileFilter{{Name: "Markdown", Extensions: extensions}}
	}
	return opts
}

func (v *viewer) pick(folder bool) {
	paths, err := openDialog(pickerOptions(v.win, folder))
	if err != nil {
		mygo.Dialog.Error(locales.SelectionError(), err.Error())
		return
	}
	v.open(paths)
}

type openBatch struct {
	group string
	paths []string
}

// Queue native events on the UI thread and scan one selection at a time
// in the background.
func (v *viewer) open(paths []string) {
	if len(paths) > 0 {
		v.pending = append(v.pending, openBatch{group: windowGroup(v.win), paths: paths})
	}
	if v.opening || len(v.pending) == 0 {
		return
	}
	batch := v.pending[0]
	v.pending = v.pending[1:]
	v.opening = true
	donegroup.Go(v.ctx, func() error {
		id, err := openPaths(v.ctx, v.state, batch.group, batch.paths)
		mygo.RunOnMain(func() {
			if v.win.IsDestroyed() {
				return
			}
			if id != "" && windowGroup(v.win) == batch.group {
				v.show(batch.group, id)
			}
			if err != nil {
				mygo.Dialog.Error(locales.OpenError(), err.Error())
			}
			v.opening = false
			v.open(nil)
		})
		return nil
	})
}

func (v *viewer) show(group, id string) {
	if err := v.win.Page().LoadURL(groupPath(group) + "?file=" + url.QueryEscape(id)); err != nil {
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
	preferences(routes)
	routes.HandleFunc("POST /mymo/update-settings", func(w http.ResponseWriter, r *http.Request) {
		win := mygo.CallerWindow(r.Context())
		w.WriteHeader(http.StatusNoContent)
		go mygo.RunOnMain(func() {
			if win != nil && !win.IsDestroyed() {
				updatePreferences(win)
			}
		})
	})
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
