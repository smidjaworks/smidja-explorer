package sqlitelib

import (
	"strings"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
)

// Search by a picture's size (board 114): the width and height as shown,
// a quarter turn swapping them (contracts.ShownSize). Every piece of SQL
// here is a constant; the bounds are bound values.
const (
	sizeKnown   = `(f.width > 0 AND f.height > 0 AND f.kind <> 'video')`
	shownWidth  = `(CASE WHEN f.turn % 2 = 1 THEN f.height ELSE f.width END)`
	shownHeight = `(CASE WHEN f.turn % 2 = 1 THEN f.width ELSE f.height END)`
	longerSide  = `max(f.width, f.height)`
	pixels      = `(CASE WHEN ` + sizeKnown + ` THEN f.width * f.height ELSE 0 END)`
)

// sizeValues are what each key compares: the value, and what the bound is
// multiplied by; a ratio compares the width with the height times it, with
// no division.
var sizeValues = map[c.SizeKey][2]string{
	c.SizeWidth:  {shownWidth, "1"},
	c.SizeHeight: {shownHeight, "1"},
	c.SizeLong:   {longerSide, "1"},
	c.SizeRatio:  {shownWidth, shownHeight},
}

// bySizes: each size term on a known size, and with Unsized only the files
// whose size is not known.
func bySizes(sel *bun.SelectQuery, q c.Query) *bun.SelectQuery {
	if q.Unsized {
		sel = sel.Where("NOT " + sizeKnown)
	}
	for _, t := range q.Sizes {
		cond, args := sizeRange(t)
		if t.Negated {
			cond = "NOT (" + cond + ")"
		}
		sel = sel.Where(sizeKnown+" AND "+cond, args...)
	}
	return sel
}

// sizeRange is the test of a term's range, without its minus; TRUE when
// it has no bound.
func sizeRange(t c.SizeTerm) (string, []any) {
	v := sizeValues[t.Key]
	var conds []string
	var args []any
	if t.Low.Set {
		conds = append(conds, v[0]+comparison(" >= ", " > ", t.Low.Open)+v[1]+" * ?")
		args = append(args, t.Low.Value)
	}
	if t.High.Set {
		conds = append(conds, v[0]+comparison(" <= ", " < ", t.High.Open)+v[1]+" * ?")
		args = append(args, t.High.Value)
	}
	if len(conds) == 0 {
		return "TRUE", args
	}
	return strings.Join(conds, " AND "), args
}

// comparison is the closed or the open operator.
func comparison(closed, open string, isOpen bool) string {
	if isOpen {
		return open
	}
	return closed
}

// byPixels sorts by width times height, the largest first unless
// ascending; a file whose size is not known last either way.
func byPixels(sel *bun.SelectQuery, ascending bool) *bun.SelectQuery {
	return sel.OrderExpr("NOT " + sizeKnown + " ASC, " + pixels + direction(ascending))
}
