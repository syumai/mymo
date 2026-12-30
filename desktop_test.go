package main

import (
	"github.com/k1LoW/mo/version"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/syumai/mymo/locales"
)

func TestWindowTargets(t *testing.T) {
	v := viewer{state: newState(t)}
	source := filepath.Join(t.TempDir(), "source.md")
	if err := os.WriteFile(source, []byte("# Source"), 0600); err != nil {
		t.Fatal(err)
	}
	id, err := add(v.state, "default", source)
	if err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{"mygo://localhost/?file=" + id, "mygo://localhost/?from=" + id + "&open=next.md"} {
		if !v.canOpenWindow(raw) {
			t.Errorf("rejected %s", raw)
		}
	}
	for _, raw := range []string{"https://example.com/?file=" + id, "mygo://localhost/?file=/tmp/path.md", "mygo://localhost/?from=unknown&open=next.md", "mygo://localhost/?file=" + id + "&open=next.md", "mygo://localhost/mymo/fonts"} {
		if v.canOpenWindow(raw) {
			t.Errorf("accepted %s", raw)
		}
	}
}

func TestLanguageSelection(t *testing.T) {
	if locales.In("ja").OpenFiles() != "ファイルを開く…" || locales.In("en").OpenFiles() != "Open Files…" {
		t.Fatal("native catalog mismatch")
	}
	h := handler(newState(t), func(bool) { t.Fatal("unexpected picker") })
	for _, tc := range []struct {
		choice, origin string
		want           int
	}{
		{"fr", "", 400}, {"ja", "https://example.com", 403},
	} {
		req := httptest.NewRequest("POST", "mygo://localhost/mymo/locale/"+tc.choice, nil)
		req.Header.Set("Origin", tc.origin)
		res := httptest.NewRecorder()
		h.ServeHTTP(res, req)
		if res.Code != tc.want {
			t.Fatalf("choice %s: got %d", tc.choice, res.Code)
		}
	}
	// WebView requests must belong to a registered window.
	res := httptest.NewRecorder()
	new(desktop).ServeHTTP(res, httptest.NewRequest("GET", "/", nil))
	if res.Code != http.StatusNotFound {
		t.Fatal(res.Code)
	}
}

func TestNamedGroups(t *testing.T) {
	v := viewer{state: newState(t)}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "file.md"), []byte("# design"), 0600); err != nil {
		t.Fatal(err)
	}
	group := "設計 100%"
	id, err := openPaths(t.Context(), v.state, group, []string{dir})
	if err != nil {
		t.Fatal(err)
	}
	prefix := "mygo://localhost" + groupPath(group)
	if !v.canOpenWindow(prefix) || !v.canOpenWindow(prefix+"?file="+id) || v.canOpenWindow("mygo://localhost/?file="+id) {
		t.Fatal("unexpected group selection")
	}
	for _, path := range []string{"/_", "/g/..", "/g/a/b", "/g/_", "/g/", "/g/docs#ref"} {
		if _, valid := parseGroup(path); valid {
			t.Errorf("accepted %q", path)
		}
	}
}

func TestAboutCredits(t *testing.T) {
	if !strings.Contains(locales.In("ja").Credits(), "k1LoW さん") {
		t.Fatal("missing Japanese credit")
	}
	dialog := aboutOptions(nil)
	if !strings.Contains(dialog.Message, "k1LoW/mo v"+version.Version) || !strings.Contains(dialog.Detail, upstreamURL) || !strings.Contains(dialog.Detail, "k1LoW") {
		t.Fatal(dialog)
	}
}
