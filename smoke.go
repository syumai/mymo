//go:build smoke

package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"
)

// Run against the real WebView. Only this build creates or edits fixtures.
func init() {
	dir, err := os.MkdirTemp("", "mymo-smoke-")
	if err != nil {
		log.Fatal(err)
	}
	first := filepath.Join(dir, "日本語 document.md")
	second := filepath.Join(dir, "second.md")
	write := func(path, body string) {
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			log.Fatal(err)
		}
	}
	write(first, "# First\n\n[Next](second.md)")
	write(second, "# Second")
	os.Args = []string{os.Args[0], first}
	mygo.App.OnWindowCreated(func(w *mygo.Window) {
		go func() {
			defer mygo.App.Quit()
			defer os.RemoveAll(dir)
			page := w.Page()
			wait := func(heading string) {
				ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
				defer cancel()
				var last any
				var err error
				for ctx.Err() == nil {
					time.Sleep(100 * time.Millisecond)
					value, evalErr := page.EvalContext(ctx, "return document.querySelector('main h1')?.textContent")
					if ctx.Err() != nil {
						break
					}
					last, err = value, evalErr
					if last == heading {
						return
					}
				}
				view, _ := page.Eval("return [location.href, document.body.innerText.slice(0,250), window.smokeError]")
				log.Fatalf("expected %q, got %v (%v), page %v", heading, last, err, view)
			}
			wait("First")
			if _, err := page.Eval(`const request = window.fetch.bind(window);
   window.fetch = async (...args) => {
     const res = await request(...args);
     if (!res.ok) window.smokeError = [res.url, res.status, await res.clone().text()];
     return res;
   };
   document.querySelector('main a[href*=second]').click()`); err != nil {
				log.Fatal(err)
			}
			wait("Second")
			write(second, "# 自動更新")
			wait("自動更新")
			fmt.Println("WebView smoke test passed")
		}()
	})
}
