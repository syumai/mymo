//go:build ignore

// This executable is built inside a disposable .app by check-update.sh.
// It simulates an older installation without contacting GitHub.
package main

import (
	"bytes"
	"context"
	"io"
	"log"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
)

type files struct{ corrupt bool }

func (files) Manifest(context.Context, bool) (io.ReadCloser, error) {
	return os.Open("dist/assets/update-darwin-universal.json")
}

func (f files) Open(_ context.Context, url string) (io.ReadCloser, error) {
	data, err := os.ReadFile(filepath.Join("dist/assets", filepath.Base(url)))
	if err != nil {
		return nil, err
	}
	if f.corrupt {
		data[len(data)/2] ^= 1
	}
	return io.NopCloser(bytes.NewReader(data)), nil
}

func main() {
	ctx := context.Background()
	mygo.App.SetVersion("0.0.0")
	for _, corrupt := range []bool{true, false} {
		mygo.Updater.SetSource(files{corrupt})
		up, err := mygo.Updater.Check(ctx)
		if err != nil || up == nil || up.Version != os.Args[1] {
			log.Fatalf("check: %v, %v", up, err)
		}
		err = up.Install(ctx, nil)
		if corrupt {
			if err == nil {
				log.Fatal("accepted damaged download")
			}
			log.Print("damaged download rejected: ", err)
		} else if err != nil {
			log.Fatal(err)
		}
	}
	mygo.App.SetVersion(os.Args[1])
	if up, err := mygo.Updater.Check(ctx); up != nil || err != nil {
		log.Fatal("already current")
	}
}
