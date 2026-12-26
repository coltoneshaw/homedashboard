package store

import "context"

// TableRows is how many rows one table holds.
type TableRows struct {
	Table string
	Rows  int64
}

// TableRowCounts counts the rows of every table in the schema except goose's
// own, by name. The seed's coverage test reads it to find a table the seed
// leaves empty.
func (db *DB) TableRowCounts(ctx context.Context) ([]TableRows, error) {
	return QueryAll(ctx, db, "count rows per table", func(row Row) (TableRows, error) {
		var out TableRows
		err := row.Scan(&out.Table, &out.Rows)
		return out, err
	}, `
		SELECT table_name::text,
		       (xpath('/row/n/text()', query_to_xml(
		           format('SELECT count(*) AS n FROM %I', table_name), false, true, '')))[1]::text::bigint
		FROM information_schema.tables
		WHERE table_schema = current_schema() AND table_type = 'BASE TABLE'
		  AND table_name <> 'goose_db_version'
		ORDER BY table_name`)
}
