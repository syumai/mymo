package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestPickerOptions(t *testing.T) {
	files := pickerOptions(nil, false)
	if !files.Multiple || files.Directory || len(files.Filters) != 1 || !slices.Equal(files.Filters[0].Extensions, extensions) {
		t.Errorf("file picker: %+v", files)
	}
	folders := pickerOptions(nil, true)
	if !folders.Multiple || !folders.Directory || len(folders.Filters) != 0 {
		t.Errorf("folder picker: %+v", folders)
	}
}

func TestMixedDrop(t *testing.T) {
	state := newState(t)
	dir := t.TempDir()
	root := filepath.Join(dir, "[1] 資料")
	write := func(path, body string) string {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	first := write(filepath.Join(root, "a.mkd"), "# First")
	readme := write(filepath.Join(root, "README.MD"), "# Welcome")
	nested := write(filepath.Join(root, "notes", "local.Markdown"), "# Nested")
	extra := write(filepath.Join(dir, "extra.mdx"), "# Extra")
	other := write(filepath.Join(dir, "other", "more.mkdn"), "# More")
	css := write(filepath.Join(root, "style.css"), "body {}")
	write(filepath.Join(root, ".git", "ignored.md"), "# Git")
	write(filepath.Join(root, ".gitignore"), "build/\n")
	write(filepath.Join(root, "build", "ignored.md"), "# Ignored")
	write(filepath.Join(root, "node_modules", "dep", "README.md"), "# Package")
	// Symlink creation may be unavailable on Windows.
	if err := os.Symlink(dir, filepath.Join(root, "loop")); err != nil {
		t.Log(err)
	}
	id, err := openPaths(t.Context(), state, "default", []string{css, root, nested, extra, filepath.Dir(other), root})
	if err != nil {
		t.Fatal(err)
	}
	files := state.Groups()[0].Files
	var got []string
	var selected string
	for _, file := range files {
		got = append(got, file.Path)
		if file.ID == id {
			selected = file.Path
		}
	}
	if selected != readme || !slices.Equal(got, []string{readme, first, nested, extra, other}) {
		t.Fatalf("selected %q, files %v", selected, got)
	}
	id, err = openPaths(t.Context(), state, "default", []string{extra, first})
	if err != nil || id != files[3].ID || len(state.Groups()[0].Files) != len(got) {
		t.Fatalf("reopen multiple files: %q, %v", id, err)
	}
}

func TestOpenSelectionErrors(t *testing.T) {
	state := newState(t)
	empty := t.TempDir()
	if id, err := openPaths(t.Context(), state, "default", nil); err != nil || id != "" {
		t.Fatalf("cancel: %q, %v", id, err)
	}
	if id, err := openPaths(t.Context(), state, "default", []string{empty}); err == nil || id != "" {
		t.Fatalf("empty: %q, %v", id, err)
	}
	file := filepath.Join(t.TempDir(), "ok.md")
	if err := os.WriteFile(file, []byte("# Good"), 0600); err != nil {
		t.Fatal(err)
	}
	if id, err := openPaths(t.Context(), state, "default", []string{empty, file}); err == nil || id == "" {
		t.Fatalf("partial selection: %q, %v", id, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := openPaths(ctx, state, "default", []string{file}); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled scan: %v", err)
	}
}
