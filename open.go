package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	mo "github.com/k1LoW/mo/desktop"
)

func markdown(path string) bool {
	return slices.Contains(extensions, strings.TrimPrefix(strings.ToLower(filepath.Ext(path)), "."))
}

// Keep the first successful selection active. mo deduplicates files already
// open, including files selected both directly and through a folder.
func openPaths(ctx context.Context, state *mo.State, paths []string) (string, error) {
	var active string
	var firstErr error
	for _, path := range paths {
		if err := ctx.Err(); err != nil {
			return active, err
		}
		id, err := addPath(ctx, state, path)
		active = cmp.Or(active, id)
		firstErr = cmp.Or(firstErr, err)
	}
	if active == "" && firstErr == nil && len(paths) > 0 {
		firstErr = errors.New("Choose Markdown files or folders containing Markdown files.")
	}
	return active, firstErr
}

func addPath(ctx context.Context, state *mo.State, path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", err
	}
	if info.IsDir() {
		return addFolder(ctx, state, abs)
	}
	if !info.Mode().IsRegular() || !markdown(abs) {
		return "", nil // Ignore unrelated files in a mixed drop.
	}
	return add(state, abs)
}

func add(state *mo.State, abs string) (string, error) {
	f, err := state.AddFile(abs, mo.DefaultGroup)
	if err != nil {
		return "", err
	}
	return f.ID, nil
}

// Walk a literal root (including names with glob characters). Avoid following
// symlinks out of the folder. Each document keeps mo's regular live preview.
func addFolder(ctx context.Context, state *mo.State, dir string) (string, error) {
	var active string
	var firstErr error
	err := fs.WalkDir(mo.FolderFS(dir), ".", func(name string, d fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			firstErr = cmp.Or(firstErr, err)
			return nil
		}
		if d.IsDir() {
			if name != "." && (d.Name() == ".git" || d.Name() == "node_modules") {
				return fs.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || !markdown(name) {
			return nil
		}
		id, err := add(state, filepath.Join(dir, filepath.FromSlash(name)))
		if err != nil {
			firstErr = cmp.Or(firstErr, err)
			return nil
		}
		if active == "" || strings.EqualFold(name, "README.md") {
			active = id
		}
		return nil
	})
	if err != nil {
		return active, err
	}
	if active == "" && firstErr == nil {
		firstErr = fmt.Errorf("No Markdown files found in %s.", dir)
	}
	return active, firstErr
}
