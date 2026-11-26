package sqlitedb

import (
	"database/sql/driver"
	"strings"

	"modernc.org/sqlite"

	"reflib/internal/tagkey"
)

// foldFunc is the SQL function fold(text): the text in lower case as Go
// writes it (strings.ToLower), which is how every *_key column is made.
// SQLite's own lower() folds ASCII letters only, so "Ärger" would stay as it
// is and no lower-case search would find it. Every connection the driver
// opens has it.
const foldFunc = "fold"

// The SQL functions tag_fold(text) and tag_alias(text) are tagkey.Fold and
// tagkey.Alias: the key of a tag's name and of an alias (ADR 0045 §3). A
// migration keys the stored names and aliases again with them.
const (
	tagFoldFunc  = "tag_fold"
	tagAliasFunc = "tag_alias"
)

func init() {
	sqlite.MustRegisterDeterministicScalarFunction(foldFunc, 1, textFunc(strings.ToLower))
	sqlite.MustRegisterDeterministicScalarFunction(tagFoldFunc, 1, textFunc(tagkey.Fold))
	sqlite.MustRegisterDeterministicScalarFunction(tagAliasFunc, 1, textFunc(tagkey.Alias))
}

// textFunc makes a SQL function of fn over text; NULL and numbers stay as
// they are.
func textFunc(fn func(string) string) func(*sqlite.FunctionContext, []driver.Value) (driver.Value, error) {
	return func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
		switch v := args[0].(type) {
		case string:
			return fn(v), nil
		case []byte:
			return fn(string(v)), nil
		default:
			return v, nil
		}
	}
}
