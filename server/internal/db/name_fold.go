package db

import (
	"database/sql/driver"
	"strings"

	"modernc.org/sqlite"
)

// gx_fold compares names ignoring case in every alphabet; SQLite's NOCASE
// only folds ASCII.
func init() {
	sqlite.MustRegisterDeterministicScalarFunction("gx_fold", 1, func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
		if s, ok := args[0].(string); ok {
			return foldName(s), nil
		}
		return args[0], nil
	})
}

func foldName(s string) string { return strings.ToLower(strings.ToUpper(s)) }
