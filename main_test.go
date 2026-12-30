package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/k1LoW/donegroup"
	mo "github.com/k1LoW/mo/desktop"
)

func newState(t *testing.T) *mo.State {
	t.Helper()
	ctx, cancel := donegroup.WithCancel(t.Context())
	state := mo.NewState(ctx)
	t.Cleanup(func() {
		state.CloseAllSubscribers()
		cancel()
		if err := donegroup.WaitWithTimeout(ctx, 3*time.Second); err != nil {
			t.Error(err)
		}
	})
	return state
}

func TestOpen(t *testing.T) {
	state := newState(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "私のメモ.MD")
	if err := os.WriteFile(path, []byte("# Hello"), 0600); err != nil {
		t.Fatal(err)
	}
	id, err := openPaths(t.Context(), state, "default", []string{path})
	if err != nil {
		t.Fatal(err)
	}
	if again, err := openPaths(t.Context(), state, "default", []string{path}); err != nil || again != id || len(state.Groups()[0].Files) != 1 {
		t.Fatalf("reopen got %q, %v", again, err)
	}
	for _, bad := range []string{"missing.md", "script.js", "binary.md"} {
		path := filepath.Join(dir, bad)
		if bad != "missing.md" {
			content := "text"
			if bad == "binary.md" {
				content = "\x00"
			}
			if err := os.WriteFile(path, []byte(content), 0600); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := openPaths(t.Context(), state, "default", []string{path}); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
	serve := handler(state, func(bool) { t.Error("unexpected dialog") })
	for route, want := range map[string]string{
		"/":             "<html",
		"/_/api/groups": id,
		"/_/api/groups/default/files/" + id + "/content": "# Hello",
	} {
		res := httptest.NewRecorder()
		serve.ServeHTTP(res, httptest.NewRequest("GET", route, nil))
		if res.Code != 200 || !strings.Contains(res.Body.String(), want) || res.Header().Get("Content-Security-Policy") == "" {
			t.Errorf("%s: response %d, expected %q with CSP", route, res.Code, want)
		}
	}
}

func TestBlockedActions(t *testing.T) {
	serve := handler(newState(t), func(bool) { t.Error("unexpected dialog") })
	for _, route := range []string{"/_/api/restart", "/_/api/shutdown", "/_/api/patterns", "/_/api/groups/default/files", "/_/api/groups/default/files/upload", "/mymo/open", "/mymo/open-folder"} {
		req := httptest.NewRequest("POST", route, nil)
		if strings.HasPrefix(route, "/mymo/") {
			req.Header.Set("Origin", "https://example.org")
		}
		res := httptest.NewRecorder()
		serve.ServeHTTP(res, req)
		if res.Code != http.StatusMethodNotAllowed && res.Code != http.StatusForbidden {
			t.Errorf("%s returned %d", route, res.Code)
		}
	}
}

func TestViewerAssociations(t *testing.T) {
	data, err := os.ReadFile("mygo.json")
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		FileAssociations []struct {
			Ext  []string
			Role string
		}
	}
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}
	a := config.FileAssociations
	if len(a) != 1 || a[0].Role != "Viewer" || !slices.Equal(a[0].Ext, extensions) {
		t.Errorf("unexpected file associations: %v", a)
	}
}

func TestInternalPage(t *testing.T) {
	for raw, want := range map[string]bool{
		"mygo://localhost/?file=123":     true,
		"mygo://localhost/group#heading": true,
		"mygo://localhost/_/api/groups":  false,
		"mygo://other/":                  false,
		"https://localhost/":             false,
		"file:///tmp/example":            false,
	} {
		if internalPage(raw) != want {
			t.Error(raw)
		}
	}
}

func TestWebView2OpenAndRefresh(t *testing.T) {
	state := newState(t)
	dir := t.TempDir()
	first := filepath.Join(dir, "first.md")
	second := filepath.Join(dir, "second.md")
	for _, path := range []string{first, second} {
		if err := os.WriteFile(path, []byte("# Hello"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	id, err := openPaths(t.Context(), state, "default", []string{first})
	if err != nil {
		t.Fatal(err)
	}
	h := webView2(handler(state, func(bool) { t.Error("unexpected dialog") }))
	for _, test := range []struct {
		origin string
		code   int
	}{
		{"http://other.localhost", 403}, {"http://mygo.localhost", 200},
	} {
		req := httptest.NewRequest("POST", "mygo://localhost/_/api/groups/default/files/open", strings.NewReader(`{"fileId":"`+id+`","path":"second.md"}`))
		req.Header.Set("Origin", test.origin)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != test.code {
			t.Fatalf("%s: got %d, %s", test.origin, w.Code, w.Body.String())
		}
	}
	snapshot := func() string {
		w := httptest.NewRecorder()
		revisions(state)(w, httptest.NewRequest("GET", "/mymo/revisions", nil))
		var files map[string]string
		if err := json.Unmarshal(w.Body.Bytes(), &files); err != nil || len(files) != 2 || files[id] == "" {
			t.Fatalf("invalid snapshot %s: %v", w.Body, err)
		}
		return w.Body.String()
	}
	before := snapshot()
	if err := os.WriteFile(second, []byte("# Updated"), 0600); err != nil {
		t.Fatal(err)
	}
	if before == snapshot() {
		t.Fatal("edit was not detected")
	}
}
