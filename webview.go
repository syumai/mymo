package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"slices"
	"strings"

	mo "github.com/k1LoW/mo/desktop"
)

// WebView2 sees http://mygo.localhost, while MyGo translates the request
// URL back to mygo://localhost. Keep the Host used by Go's origin checks
// consistent with the browser for this exact mapping only.
func webView2(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Scheme == "mygo" && r.Host == "localhost" && r.Header.Get("Origin") == "http://mygo.localhost" {
			r.Host = "mygo.localhost"
		}
		next.ServeHTTP(w, r)
	})
}

// A WebView2 scheme request buffers small responses until EOF. An SSE
// stream never finishes, and mo's watcher cannot watch individual files
// on Windows. Return just the open document IDs and their revisions.
func revisions(state *mo.State) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		files := map[string]string{}
		groups := state.Groups()
		slices.SortFunc(groups, func(a, b mo.Group) int { return strings.Compare(a.Name, b.Name) })
		for _, group := range groups {
			for pos, f := range group.Files {
				rev := fmt.Sprintf("%s/%d", group.Name, pos)
				if info, err := os.Stat(f.Path); err == nil {
					rev += fmt.Sprintf("/%d/%d", info.ModTime().UnixNano(), info.Size())
				}
				files[f.ID] += rev + "\n"
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(files)
	}
}
