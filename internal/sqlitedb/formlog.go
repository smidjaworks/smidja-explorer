package sqlitedb

import (
	"context"
	"strings"

	"github.com/uptrace/bun"
)

// Bun puts the values into the SQL it sends. A value it cannot write (a
// string with a NUL in it, a JSON value that does not marshal) becomes
// "?!(" and bun's error in the SQL, and SQLite answers only
// `unrecognized token: "!"`. formLog logs bun's error beside it, without
// the rest of the query, so the log names the value that could not go in.
type formLog struct{}

// unformed starts what bun writes in place of a value it cannot write.
const unformed = "?!("

func (formLog) BeforeQuery(ctx context.Context, _ *bun.QueryEvent) context.Context { return ctx }

func (formLog) AfterQuery(_ context.Context, e *bun.QueryEvent) {
	if e.Err == nil {
		return
	}
	if why, ok := formError(e.Query); ok {
		logger.Error("query not formed", "why", why, "err", e.Err)
	}
}

// formError is the first error bun wrote into query in place of a value,
// up to its closing parenthesis; false when there is none.
func formError(query string) (string, bool) {
	i := strings.Index(query, unformed)
	if i < 0 {
		return "", false
	}
	rest := query[i+len(unformed):]
	depth := 1
	for j, r := range rest {
		switch r {
		case '(':
			depth++
		case ')':
			if depth--; depth == 0 {
				return rest[:j], true
			}
		}
	}
	return rest, true
}
