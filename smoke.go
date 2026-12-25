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
	folder := filepath.Join(dir, "folder")
	if err := os.MkdirAll(filepath.Join(folder, "nested"), 0700); err != nil {
		log.Fatal(err)
	}
	write(filepath.Join(folder, "README.md"), "# Folder")
	write(filepath.Join(folder, "nested", "child.MD"), "# Nested")
	third := filepath.Join(dir, "third.md")
	write(third, "# Third")
	// Drive the real buttons, protocol handler and viewer, substituting only
	// the OS dialog so CI can exercise both picker modes unattended.
	openDialog = func(opts mygo.OpenDialogOptions) ([]string, error) {
		if opts.Directory {
			return []string{folder}, nil
		}
		return []string{first, third}, nil
	}
	startup := filepath.Join(dir, "startup.md")
	write(startup, "# Startup")
	os.Args = []string{os.Args[0], startup}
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
			click := func(selector string) {
				if _, err := page.Eval(fmt.Sprintf("document.querySelector(%q).click()", selector)); err != nil {
					log.Fatal(err)
				}
			}
			wait("Startup")
			click(`button[aria-label="Open Files…"]`)
			wait("First")
			if ok, err := page.Eval(`return !!document.querySelector('[title$="third.md"]')`); err != nil || ok != true {
				log.Fatal("multiple selection failed: ", err)
			}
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
			click(`button[aria-label="Open Folders…"]`)
			wait("Folder")
			if ok, err := page.Eval(`return !!document.querySelector('[title$="child.MD"]')`); err != nil || ok != true {
				log.Fatal("nested document missing: ", err)
			}
			fmt.Println("WebView smoke test passed")
		}()
	})
}
