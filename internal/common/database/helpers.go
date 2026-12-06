package database

import "strings"

// RowScanner is implemented by sql.Row and sql.Rows.
type RowScanner interface {
	Scan(dest ...any) error
}

// Paginate normalizes list query bounds.
func Paginate(limit, offset int) (int, int) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}

// NullIfEmpty returns nil for blank strings (SQL NULL).
func NullIfEmpty(s string) any {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return s
}
