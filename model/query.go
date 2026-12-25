package model

import "go.laravel.com/db"

// Query is the builder a filter clause receives. DB is the Laravel Go query
// when the caller has one. SQL and Bindings are filled from ToSQL for logging
// and explain. Table is the from-table used by DB relation filters.
type Query struct {
	SQL      string
	Bindings []any
	DB       *db.Query
	Table    string
	Model    *FilterModel
	Err      error
}
