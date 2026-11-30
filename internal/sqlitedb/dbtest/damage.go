package dbtest

import (
	"bytes"
	"os"
	"testing"
)

// PageSize is SQLite's page size, which every file of the app keeps.
const PageSize = 4096

// DamagedCopy copies the closed database file from to to and overwrites
// the last but one page of the copy with bytes no page holds, as a failing
// disk would: the header and the schema stay readable, so the file opens
// and only a check, or a read of that page, finds the damage. from needs at
// least four pages.
func DamagedCopy(t testing.TB, from, to string) {
	t.Helper()
	data, err := os.ReadFile(from)
	Must(t, err)
	pages := len(data) / PageSize
	if pages < 4 {
		t.Fatalf("%s has %d pages; a damaged copy needs at least 4", from, pages)
	}
	junk := bytes.Repeat([]byte{0xA5}, PageSize)
	p := pages - 2 // from 0 here: SQLite's page 1 is 0
	copy(data[p*PageSize:(p+1)*PageSize], junk)
	Must(t, os.WriteFile(to, data, 0o644))
}
