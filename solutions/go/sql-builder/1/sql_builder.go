package sqlbuilder

import "strings"

// ColumnValue represents a single database column and its corresponding value
// to be used in SQL INSERT statements.
type ColumnValue struct {
	Column string
	Value  string
}

// BuildSelectQuery generates a valid SQL SELECT query for the specified table and columns.
// If the columns slice is empty or nil, it defaults to the wildcard "*".
func BuildSelectQuery(table string, columns []string) string {
	var sb strings.Builder
	sb.WriteString("SELECT ")
	if columns != nil && len(columns) > 0 {
		for idx, val := range columns {
			sb.WriteString(val)
			if idx != len(columns) - 1{
				sb.WriteString(", ")
			}
		}
	} else {
		sb.WriteString("*")
	}
	sb.WriteString(" FROM ")
	sb.WriteString(table)
	sb.WriteString(";")

	return sb.String()
}

// BuildBatchInserts generates a slice of individual SQL INSERT statements for the provided rows.
// Empty rows are skipped, and values must be enclosed in single quotes.
func BuildBatchInserts(table string, rows [][]ColumnValue) []string {
	var queries []string
	var builder strings.Builder

	for _, row := range rows {
		if len(row) == 0 {
			continue
		}

		builder.WriteString("INSERT INTO ")
		builder.WriteString(table)
		builder.WriteString(" (")

		for i, col := range row {
			if i > 0 {
				builder.WriteString(", ")
			}
			builder.WriteString(col.Column)
		}

		builder.WriteString(") VALUES (")

		for i, col := range row {
			if i > 0 {
				builder.WriteString(", ")
			}

			builder.WriteByte('\'')
			builder.WriteString(col.Value)
			builder.WriteByte('\'')
		}

		builder.WriteString(");")

		queries = append(queries, builder.String())
		builder.Reset()
	}

	return queries
}
