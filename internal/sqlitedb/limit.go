package sqlitedb

import (
	"math"

	"github.com/uptrace/bun"
)

// Limit applies the rule of every limit the stores take (contracts), as
// sel.Apply(Limit(n)): at most limit rows, all of them for a negative
// limit, none for 0. Bun writes no LIMIT for 0 or less, which would list
// every row, and an OFFSET without a LIMIT, which SQLite refuses: so a
// LIMIT is always written, and 0 asks for rows that cannot be.
func Limit(limit int) func(sel *bun.SelectQuery) *bun.SelectQuery {
	return func(sel *bun.SelectQuery) *bun.SelectQuery {
		switch {
		case limit == 0:
			return sel.Where("0 = 1").Limit(1)
		case limit < 0:
			return sel.Limit(math.MaxInt64)
		}
		return sel.Limit(int64(limit))
	}
}
