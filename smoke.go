//go:build smoke

package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
)

// Run against the real WebView. Only this build creates or edits fixtures.
func init() {
	// Keep language changes local to this smoke run.
	if err := os.Setenv("MYGO_LOCALE", "en"); err != nil {
		log.Fatal(err)
	}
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
	write(first, "# First\n\n日本語の本文、日本**語**。\n\nGoogle、Go、Go言語、Go**言語**。\n\nA\n\nAB\n\nABC\n\n[Next](second.md)\n\n"+
		"needle\n\n"+strings.Repeat("more text\n\n", 60)+"needle\n\nneedle")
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
		if len(mygo.Windows()) > 1 {
			return
		}
		go func() {
			defer mygo.App.Quit()
			defer os.RemoveAll(dir)
			page := w.Page()
			waitFor := func(script, heading string) {
				ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
				defer cancel()
				var last any
				var err error
				for ctx.Err() == nil {
					time.Sleep(100 * time.Millisecond)
					value, evalErr := page.EvalContext(ctx, script)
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
			wait := func(heading string) { waitFor("return document.querySelector('main h1')?.textContent", heading) }
			click := func(selector string) {
				if _, err := page.Eval(fmt.Sprintf("document.querySelector(%q).click()", selector)); err != nil {
					log.Fatal(err)
				}
			}
			arrow := func(key, heading string, handled bool) {
				script := fmt.Sprintf(`return !document.body.dispatchEvent(new KeyboardEvent("keydown", {key:%q, bubbles:true, cancelable:true}))`, key)
				if got, err := page.Eval(script); err != nil || got != handled {
					log.Fatalf("%s handled=%v, expected %v: %v", key, got, handled, err)
				}
				wait(heading)
			}
			wait("Startup")
			initialMode, err := page.Eval(`return document.querySelector('button[aria-label="Tree view"]').getAttribute("aria-pressed")`)
			if err != nil {
				log.Fatal(err)
			}
			click(`button[aria-label="Open Files…"]`)
			wait("First")
			waitFor("return document.querySelector('.markdown-body')?.lang", "ja")
			run := func(script string) {
				if _, err := page.Eval(script); err != nil {
					log.Fatal(err)
				}
			}
			run(`document.body.dispatchEvent(new KeyboardEvent("keydown",{key:"f",ctrlKey:true,bubbles:true}))`)
			waitFor("return document.activeElement?.getAttribute('aria-label')", "Find in Page")
			typeQuery := func(query string) {
				run(fmt.Sprintf(`const input=document.querySelector("#mymo-find input");
					Object.getOwnPropertyDescriptor(HTMLInputElement.prototype,"value").set.call(input,%q);
					input.dispatchEvent(new Event("input",{bubbles:true}))`, query))
			}
			typeQuery("日本語")
			count := "return document.querySelector('#mymo-find output')?.textContent"
			waitFor(count, "1 / 2")
			run(`document.activeElement.dispatchEvent(new KeyboardEvent("keydown",{key:"Enter",bubbles:true}))`)
			waitFor(count, "2 / 2")
			run(`document.activeElement.dispatchEvent(new KeyboardEvent("keydown",{key:"Enter",shiftKey:true,bubbles:true}))`)
			waitFor(count, "1 / 2")
			waitFor(`return document.querySelector(".mymo-find-marks .current span") ? "ready" : ""`, "ready")
			// IME conversion must invalidate the old prefix, even when the final
			// value is delivered by compositionend without a trailing input event.
			typeQuery("Go")
			waitFor(count, "1 / 4")
			run(`document.activeElement.dispatchEvent(new CompositionEvent("compositionstart",{bubbles:true}))`)
			waitFor(count, "")
			noHighlights := `return document.querySelector(".mymo-find-marks") ? "stale" : "clear"`
			waitFor(noHighlights, "clear")
			typeQuery("Goげんご")
			run(`const input=document.activeElement;
				input.dispatchEvent(new KeyboardEvent("keydown",{key:"Enter",isComposing:true,bubbles:true}));
				Object.getOwnPropertyDescriptor(HTMLInputElement.prototype,"value").set.call(input,"Go言語");
				input.dispatchEvent(new CompositionEvent("compositionend",{data:"言語",bubbles:true}))`)
			waitFor(count, "1 / 2")
			// Check the painted boxes against the expected document text, not
			// just the match counter. The second match crosses bold markup.
			exactMatches := `const groups = document.querySelectorAll(".mymo-find-marks > div");
				const p = Array.from(document.querySelectorAll("article p")).find(p=>p.textContent.startsWith("Google"));
				const r = new Range();
				const offset = p.firstChild.data.indexOf("Go言語");
				r.setStart(p.firstChild, offset);
				r.setEnd(p.firstChild, offset+4);
				const expected = r.getBoundingClientRect();
				const actual = groups[0]?.querySelector("span")?.getBoundingClientRect();
				return groups.length === 2 && groups[0].classList.contains("current") &&
					groups[1].children.length > 1 && Math.abs(actual.left-expected.left)<1 &&
					Math.abs(actual.right-expected.right)<1 ? "exact" : ""`
			waitFor(exactMatches, "exact")
			typeQuery("Go言語X")
			waitFor(count, "No matches")
			waitFor(noHighlights, "clear")
			typeQuery("Go")
			waitFor(count, "1 / 4")
			typeQuery("Go言語")
			waitFor(count, "1 / 2")
			waitFor(exactMatches, "exact")
			click(`#mymo-find button[aria-label="Previous match"]`)
			waitFor(count, "2 / 2")
			click(`#mymo-find button[aria-label="Next match"]`)
			waitFor(count, "1 / 2")
			// Replace the Japanese query, then extend the Latin prefix one key
			// at a time. No mark may remain on an earlier, shorter line.
			for i, query := range []string{"A", "AB", "ABC"} {
				// Exercise input even when React's value tracker already knows
				// the new value and does not synthesize a change event.
				run(fmt.Sprintf(`const input = document.querySelector("#mymo-find input");
					input.value = %q;
					input.dispatchEvent(new InputEvent("input", {bubbles:true, inputType:"insertText"}))`, query))
				waitFor(count, fmt.Sprintf("1 / %d", 3-i))
				waitFor(`const marks = Array.from(document.querySelectorAll(".mymo-find-marks span"));
					const lines = Array.from(document.querySelectorAll("article p")).filter(p=>p.textContent.startsWith("A"));
					return marks.map(mark => lines.find(p => {
						const rect = p.getBoundingClientRect();
						const y = mark.getBoundingClientRect().top;
						return y >= rect.top-1 && y < rect.bottom;
					})?.textContent).join(",")`, []string{"A,AB,ABC", "AB,ABC", "ABC"}[i])
			}
			// Scrolling past the first heading updates mo's sticky label. Hidden
			// WebViews can suspend the animation frame that normally updates it.
			typeQuery("needle")
			waitFor(count, "1 / 3")
			click(`#mymo-find button[aria-label="Next match"]`)
			waitFor(count, "2 / 3")
			run(`const label = document.querySelector("article.markdown-body").previousElementSibling;
				label.firstChild.data = "First - 日本語 document.md";
				window.labelSettled = false;
				setTimeout(() => { window.labelSettled = true; }, 180)`)
			waitFor(`return window.labelSettled ? "ready" : ""`, "ready")
			waitFor(count, "2 / 3")
			waitFor(`const box = document.querySelector("main > .overflow-y-auto");
				const current = document.querySelector(".mymo-find-marks .current span")?.getBoundingClientRect();
				return box.scrollTop > 0 && current?.bottom <= box.getBoundingClientRect().bottom ? "visible" : ""`, "visible")
			click(`#mymo-find button[aria-label="Next match"]`)
			waitFor(count, "3 / 3")
			click(`#mymo-find button[aria-label="Next match"]`)
			waitFor(count, "1 / 3")
			run(`document.activeElement.dispatchEvent(new KeyboardEvent("keydown",{key:"Escape",bubbles:true}))`)
			waitFor("return document.getElementById('mymo-find') ? 'open' : 'closed'", "closed")
			waitFor(noHighlights, "clear")
			if ok, err := page.Eval(`return !!document.querySelector('[title$="third.md"]')`); err != nil || ok != true {
				log.Fatal("multiple selection failed: ", err)
			}
			// New windows share the whole list, but arrow navigation is local.
			var other *viewer
			mygo.RunOnMain(func() { other = app.duplicate(w) })
			page = other.win.Page()
			wait("First")
			waitFor(`return String(document.querySelectorAll("aside nav a").length)`, "3")
			if _, err := page.Eval(`document.querySelector('button[aria-label="Tree view"][aria-pressed="true"]')?.click()`); err != nil {
				log.Fatal(err)
			}
			waitFor(`return document.querySelector('button[aria-label="Tree view"]').getAttribute("aria-pressed")`, "false")
			arrow("ArrowRight", "Third", true)
			arrow("ArrowRight", "Third", false)
			arrow("ArrowLeft", "First", true)
			arrow("ArrowLeft", "Startup", true)
			arrow("ArrowLeft", "Startup", false)
			page = w.Page()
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
			page = other.win.Page()
			waitFor(`return document.querySelector('[title$="second.md"]') ? "added" : ""`, "added")
			wait("Startup")
			// Reorder from one window and close a file from the other.
			page = w.Page()
			if _, err := page.Eval(`const res = await fetch("/_/api/groups");
				const [{files}] = await res.json();
				const fileIds = files.reverse().map(file => file.id);
				await fetch("/_/api/groups/default/reorder", {method:"PUT",body:JSON.stringify({fileIds})})`); err != nil {
				log.Fatal(err)
			}
			page = other.win.Page()
			waitFor(`return document.querySelector("aside nav a")?.title.endsWith("second.md") ? "reordered" : ""`, "reordered")
			arrow("ArrowLeft", "First", true)
			click(`button[aria-label="Close file"]`)
			page = w.Page()
			waitFor(`return String(document.querySelectorAll("aside nav a").length)`, "3")
			wait("Second")
			other.win.Close()
			write(second, "# 自動更新")
			wait("自動更新")
			click(`button[aria-label="Open Folders…"]`)
			wait("Folder")
			if ok, err := page.Eval(`return !!document.querySelector('[title$="child.MD"]')`); err != nil || ok != true {
				log.Fatal("nested document missing: ", err)
			}
			if _, err := page.Eval(`document.querySelector('button[aria-label="Tree view"][aria-pressed="false"]')?.click()`); err != nil {
				log.Fatal(err)
			}
			waitFor(`return document.querySelector('button[aria-label="Tree view"]').getAttribute("aria-pressed")`, "true")
			click(`button[aria-label="Sidebar"]`)
			arrow("ArrowLeft", "Nested", true)
			click(`button[aria-label="Sidebar"]`)
			waitFor(`return document.querySelector('aside nav a[aria-current="page"]')?.title.endsWith("child.MD") ? "nested" : ""`, "nested")
			arrow("ArrowRight", "Folder", true)
			if initialMode == "false" {
				click(`button[aria-label="Tree view"]`)
			}
			click(`button[aria-label="Search"]`)
			waitFor(`return document.activeElement?.tagName`, "INPUT")
			if handled, err := page.Eval(`return !document.activeElement.dispatchEvent(new KeyboardEvent("keydown",{key:"ArrowLeft",bubbles:true,cancelable:true}))`); err != nil || handled != false {
				log.Fatal("intercepted a search field arrow key: ", err)
			}
			click(`button[aria-label="Search"]`)
			click("#mymo-preferences")
			arrow("ArrowLeft", "Folder", false)
			waitFor("return document.querySelector('#mymo-settings-title')?.textContent", "Settings")
			waitFor("return document.querySelectorAll('#mymo-settings select')[2]?.options.length > 1 ? 'ready' : ''", "ready")
			if _, err := page.Eval(`document.querySelector('#mymo-settings').close();
              void fetch("/mymo/locale/ja", {method:"POST"})`); err != nil {
				log.Fatal(err)
			}
			waitFor("return document.querySelector('#mymo-preferences')?.title", "設定")
			wait("Folder")
			waitFor("return document.querySelector('button[aria-label=サイドバー]')?.title", "サイドバーの表示を切り替える")
			// Use a fresh group, then open from the picker and switch back.
			mygo.RunOnMain(func() { other = app.duplicate(w) })
			page = other.win.Page()
			wait("Folder")
			page = w.Page()
			newGroup := filepath.Base(dir) + " 資料"
			click("#mymo-new-group")
			if _, err := page.Eval(fmt.Sprintf(`const dialog=document.querySelector("#mymo-group-dialog");
                dialog.querySelector("input").value=%q;
                dialog.querySelector("form").requestSubmit()`, newGroup)); err != nil {
				log.Fatal(err)
			}
			groupValue := "return document.getElementById('mymo-groups')?.value"
			waitFor(groupValue, newGroup)
			wait("mymo")
			click("main button")
			wait("First")
			waitFor(groupValue, newGroup)
			waitFor("return String(document.querySelectorAll('aside nav a').length)", "2")
			page = other.win.Page()
			waitFor(groupValue, "default")
			waitFor("return String(document.getElementById('mymo-groups').options.length >= 2)", "true")
			page = w.Page()
			if _, err := page.Eval(`const groups=document.getElementById("mymo-groups"); groups.value="default";groups.dispatchEvent(new Event("change",{bubbles:true}));`); err != nil {
				log.Fatal(err)
			}
			waitFor(groupValue, "default")
			if _, err := page.Eval(fmt.Sprintf(`localStorage.removeItem("mymo-group:"+%q)`, newGroup)); err != nil {
				log.Fatal(err)
			}
			fmt.Println("WebView smoke test passed")
		}()
	})
}
