package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/syumai/mymo/locales"
)

func TestWindowSeed(t *testing.T) {
	v := viewer{state: newState(t)}
	source := filepath.Join(t.TempDir(), "source.md")
	if err := os.WriteFile(source, []byte("# Source"), 0600); err != nil {
		t.Fatal(err)
	}
	id, err := add(v.state, source)
	if err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{"mygo://localhost/?file=" + id, "mygo://localhost/?from=" + id + "&open=next.md"} {
		if seed, ok := v.windowSeed(raw); !ok || seed != source {
			t.Errorf("%s: %q, %v", raw, seed, ok)
		}
	}
	for _, raw := range []string{"https://example.com/?file=" + id, "mygo://localhost/?file=/tmp/path.md", "mygo://localhost/?from=unknown&open=next.md", "mygo://localhost/?file=" + id + "&open=next.md", "mygo://localhost/mymo/fonts"} {
		if _, ok := v.windowSeed(raw); ok {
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
