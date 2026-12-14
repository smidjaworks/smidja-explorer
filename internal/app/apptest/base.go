package apptest

import (
	"reflib/internal/app/base"
	"reflib/internal/index"

	c "reflib/internal/contracts"
)

// NewBase is a base on lib with the platform and the files given, a run of
// its own and a scanner over lib and files, as the assembly makes it; a
// test sets the rest it needs.
func NewBase(lib c.Library, plat c.Platform, files c.Files) *base.Base {
	return &base.Base{Lib: lib, Plat: plat, Files: files, Run: ARun(), Scan: &index.Scanner{Store: lib, Files: files}}
}
