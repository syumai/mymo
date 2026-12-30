// Package desktop exposes the small subset of mo used by mymo. The local
// module path allows this adapter to import mo's internal packages.
package desktop

import (
	"io/fs"

	"github.com/k1LoW/mo/internal/gitignore"
	"github.com/k1LoW/mo/internal/server"
)

type State = server.State
type Group = server.Group

const DefaultGroup = server.DefaultGroup

var ResolveGroupName = server.ResolveGroupName
var NewState = server.NewState
var NewHandler = server.NewHandler

// FolderFS uses the same Git ignore rules as mo's directory expansion.
func FolderFS(dir string) fs.FS {
	return gitignore.NewChecker(dir).DirFS(dir)
}
