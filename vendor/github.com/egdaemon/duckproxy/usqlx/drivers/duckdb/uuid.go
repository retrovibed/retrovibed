package duckdb

import (
	"database/sql"

	duckdbgo "github.com/duckdb/duckdb-go/v2"
)

// NullUUID scans a duckdb UUID column so the shell prints it in its canonical text form.
//
// duckdb hands a UUID to database/sql as the 16 raw bytes, which is indistinguishable from a BLOB
// once it has been scanned into an interface{}, so the shell printed it as an escaped byte string.
type NullUUID struct {
	sql.Null[duckdbgo.UUID]
}

// String implements fmt.Stringer, a NULL is empty.
func (t NullUUID) String() string {
	if !t.Valid {
		return ""
	}

	return t.V.String()
}

// columnTypes chooses what each column is scanned into when the shell prints a result.
func columnTypes(col *sql.ColumnType) (interface{}, error) {
	switch col.DatabaseTypeName() {
	case "UUID":
		return new(NullUUID), nil
	}

	return new(interface{}), nil
}
