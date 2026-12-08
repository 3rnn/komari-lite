package metric

import (
	"fmt"
	"strings"
)

// dialect renders the SQL used by the metric store.
type dialect interface {
	placeholder(n int) string
	insertDefinitionSQL(t tables) string
	upsertPointSQL(t tables, rowCount int) string
	// jsonExtractEquals renders a boolean predicate comparing the text value at
	// key inside a JSON column to a bind placeholder. The key is interpolated
	// into the SQL (callers must restrict it to a safe charset); the compared
	// value is always bound.
	//
	// jsonExtractEquals renders a Boolean predicate that compares the text value corresponding to the key in the JSON column and
	// Binding placeholder. key will be inserted into SQL (caller must restrict to safe character set); the value being compared
	// Always passed in via bind parameters.
	jsonExtractEquals(column, key, placeholder string) string
	// upsertRollupSQL builds a single-row upsert for one rollup bucket cell.
	//
	// upsertRollupSQL Constructs a single-row upsert for a single rollup bucket unit.
	upsertRollupSQL(t tables) string
	// upsertCompactionWatermarkSQL builds a single-row upsert for the metric's
	// persisted compaction watermark.
	upsertCompactionWatermarkSQL(t tables) string
}

// tables stores the physical table names used by a Store.
//
// tables holds the actual table names used by Store.
type tables struct {
	// definitions is the metric definitions table.
	//
	// definitions is the metric definition table.
	definitions string
	// points is the raw points table.
	//
	// points is the original sample point table.
	points string
	// rollups is the downsampled rollups table.
	//
	// rollups are downsampled rollup tables.
	rollups string
	// watermarks stores the last successfully compacted raw boundary per metric.
	//
	// watermarks holds the raw bounds to which each metric was last successfully compressed.
	watermarks string
	// SQLite V3 stores repeated series identity once and keeps point/rollup
	// values in narrow tables. Legacy stores leave these names unused.
	series       string
	labels       string
	resolutions  string
	pointValues  string
	pointBlocks  string
	pointAxes    string
	rollupValues string
	rollupBlocks string
	rollupAxes   string
}

// sqliteDialect implements SQL rendering for SQLite.
//
// sqliteDialect implements the SQLite dialect.
type sqliteDialect struct{}

// placeholder returns a bind placeholder for this SQL dialect.
//
// placeholder returns SQLite's bind parameter placeholder.
func (sqliteDialect) placeholder(int) string { return "?" }

// insertDefinitionSQL builds SQL for inserting or updating a metric definition.
//
// insertDefinitionSQL constructs a SQLite metric definition upsert SQL.
func (sqliteDialect) insertDefinitionSQL(t tables) string {
	return fmt.Sprintf(`INSERT INTO %s
		(name, type, unit, description, retention_days, metadata, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(name) DO UPDATE SET
			type = excluded.type,
			unit = excluded.unit,
			description = excluded.description,
			retention_days = excluded.retention_days,
			metadata = excluded.metadata,
			updated_at = excluded.updated_at`, t.definitions)
}

// upsertPointSQL builds SQL for inserting or updating metric points.
//
// upsertPointSQL constructs SQLite sample point batch upsert SQL.
func (sqliteDialect) upsertPointSQL(t tables, rowCount int) string {
	return buildInsertPointsSQL(t.points, sqliteDialect{}, rowCount, `ON CONFLICT(metric_name, entity_id, tags_hash, ts_nano) DO UPDATE SET
		value = excluded.value,
		tags = excluded.tags,
		labels = excluded.labels,
		created_at = excluded.created_at`)
}

// upsertCompactionWatermarkSQL builds the SQLite watermark upsert.
func (sqliteDialect) upsertCompactionWatermarkSQL(t tables) string {
	return fmt.Sprintf(`INSERT INTO %s
		(metric_name, watermark_nano, updated_at)
		VALUES (?, ?, ?)
		ON CONFLICT(metric_name) DO UPDATE SET
			watermark_nano = excluded.watermark_nano,
			updated_at = excluded.updated_at`, t.watermarks)
}

// buildInsertPointsSQL builds a multi-row insert statement for metric points.
//
// buildInsertPointsSQL constructs multi-row sample point INSERT/UPSERT SQL.
func buildInsertPointsSQL(table string, d dialect, rowCount int, suffix string) string {
	var b strings.Builder
	b.WriteString("INSERT INTO ")
	b.WriteString(table)
	b.WriteString(" (metric_name, entity_id, tags_hash, ts_nano, value, tags, labels, created_at) VALUES ")
	arg := 1
	rows := make([]string, rowCount)
	for i := 0; i < rowCount; i++ {
		parts := make([]string, 8)
		for j := range parts {
			parts[j] = d.placeholder(arg)
			arg++
		}
		rows[i] = "(" + strings.Join(parts, ", ") + ")"
	}
	b.WriteString(strings.Join(rows, ", "))
	if suffix != "" {
		b.WriteByte(' ')
		b.WriteString(suffix)
	}
	return b.String()
}

// tableName combines a table prefix and logical table name.
//
// tableName generates the actual table name using the table name prefix and the logical table name.
func tableName(prefix, name string) string {
	return prefix + name
}

// insertDefinitionOnlySQL builds a plain INSERT (no upsert clause) for a metric
// definition. CreateMetric uses it so a duplicate name surfaces as a unique
// constraint violation instead of silently overwriting the existing row.
//
// insertDefinitionOnlySQL constructs a normal INSERT (without upsert) for
// CreateMetric maintains "create-only" semantics; duplicate names are exposed as unique constraint errors.
func insertDefinitionOnlySQL(d dialect, t tables) string {
	cols := "(name, type, unit, description, retention_days, metadata, created_at, updated_at)"
	ph := []string{
		d.placeholder(1),
		d.placeholder(2),
		d.placeholder(3),
		d.placeholder(4),
		d.placeholder(5),
		d.placeholder(6),
		d.placeholder(7),
		d.placeholder(8),
	}
	return fmt.Sprintf("INSERT INTO %s %s VALUES (%s)", t.definitions, cols, strings.Join(ph, ", "))
}

// sqlSingleQuote escapes a string for safe inclusion inside a single-quoted SQL
// string literal by doubling embedded single quotes.
//
// sqlSingleQuote Safely escapes single-quoted strings that can be placed in SQL by doubling the single quotes.
// The content of the literal.
func sqlSingleQuote(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}

// sqlJSONPathQuoted builds a quoted JSON path member access ($."key") for the
// given object key and returns it ready to embed inside a single-quoted SQL
// string literal. Using the quoted form ($."key") rather than the bare form
// ($.key) is required for keys that contain dots, hyphens, spaces or other
// characters the JSON path grammar would otherwise interpret (e.g. a dot is a
// member separator, so the bare path "$.region.zone" would look up nested
// member "zone" of object "region" instead of the flat key "region.zone").
//
// Escaping is applied in two layers, innermost first:
//  1. JSON path string escaping inside the double quotes: backslash and double
//     quote are backslash-escaped.
//  2. SQL string-literal escaping of the whole path: single quotes doubled.
//
// sqlJSONPathQuoted Constructs a quoted JSON path member access ($."key") for the given object key,
// And returns results that can be embedded in SQL single-quoted string literals. Must use quoted form ($."key"),
// Instead of the bare form ($.key), because it contains dots, hyphens, spaces, or other JSON path syntax characters
// key can be misinterpreted; for example, the dot is the member separator, so the bare path "$.region.zone" will find the object
// Nested member "zone" of "region" instead of flat key "region.zone".
//
// Escapes are applied in two layers from the inside to the outside:
//  1. JSON path string escaping within double quotes: backslashes and double quotes are escaped with backslashes.
//  2. SQL string literal escaping of the entire path: double the single quotes.
func sqlJSONPathQuoted(key string) string {
	escaped := strings.ReplaceAll(key, "\\", "\\\\")
	escaped = strings.ReplaceAll(escaped, "\"", "\\\"")
	return sqlSingleQuote("$.\"" + escaped + "\"")
}

// jsonExtractEquals renders a JSON equality predicate.
//
// jsonExtractEquals constructs a SQLite JSON field equality filter expression.
func (sqliteDialect) jsonExtractEquals(column, key, placeholder string) string {
	return fmt.Sprintf("json_extract(%s, '%s') = %s", column, sqlJSONPathQuoted(key), placeholder)
}

// sqlAggValueExpr returns the SQL value expression that computes agg over the
// "value" column and whether SQLite can push it down. Aggregations that need
// the ordered raw series, percentiles, and population standard deviation are
// computed in memory.
func sqlAggValueExpr(agg Aggregation) (string, bool) {
	switch agg {
	case AggAvg:
		return "AVG(value)", true
	case AggMin:
		return "MIN(value)", true
	case AggMax:
		return "MAX(value)", true
	case AggSum:
		return "SUM(value)", true
	case AggCount:
		return "COUNT(*)", true
	default:
		return "", false
	}
}
