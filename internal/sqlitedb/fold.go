package sqlitedb

import (
	"database/sql/driver"
	"strings"

	"modernc.org/sqlite"
)

// foldFunc is the SQL function fold(text): the text in lower case as Go
// writes it (strings.ToLower), which is how every *_key column is made.
// SQLite's own lower() folds ASCII letters only, so "Ärger" would stay as it
// is and no lower-case search would find it. Every connection the driver
// opens has it.
const foldFunc = "fold"

func init() {
	sqlite.MustRegisterDeterministicScalarFunction(foldFunc, 1, fold)
}

func fold(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
	switch v := args[0].(type) {
	case string:
		return strings.ToLower(v), nil
	case []byte:
		return strings.ToLower(string(v)), nil
	default:
		return v, nil // NULL and numbers stay as they are
	}
}
