// Package desktop exposes the small subset of mo used by mymo. The local
// module path allows this adapter to import mo's internal packages.
package desktop

import (
	"github.com/k1LoW/mo/internal/server"
)

type State = server.State

const DefaultGroup = server.DefaultGroup

var NewState = server.NewState
var NewHandler = server.NewHandler
