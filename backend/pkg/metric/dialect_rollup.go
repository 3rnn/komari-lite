package metric

import (
	"fmt"
	"strings"
)

// rollupColumns is the fixed column list for the rollups table, shared by the
// upsert builder and the row scanner so they cannot drift apart. tags_hash is a
// stable fingerprint of the (canonical) tag set; tags carries the tag map itself
// so reads can return it and tag filters can be pushed down. Including the tag
// dimension in the key is what keeps each distinct tag combination (e.g. a GPU
// device_index) as its own rollup series instead of being merged together.
//
// rollupColumns is a fixed column list of the rollups table, shared by the upsert constructor and row scanner.
// Avoid drifting between the two. tags_hash is a stable fingerprint of the (normalized) tag collection; tags carries the tag map
// itself, so it can be returned when reading, and also push down tag filtering. Incorporating the label dimension into the key allows
// Each different label combination (e.g. GPU's device_index) is retained as its own rollup sequence,
// rather than being merged together.
const rollupColumns = "metric_name, entity_id, tags_hash, tags, resolution_nano, bucket_nano, " +
	"count, sum, sum_sq, min_val, max_val, first_val, first_ts, last_val, last_ts, digest, created_at"

// rollupColumnCount is the number of columns in rollupColumns.
//
// rollupColumnCount is the number of columns in rollupColumns.
const rollupColumnCount = 17

// upsertRollupSQL builds a single-row upsert for a rollup cell, keyed by
// (metric_name, entity_id, tags_hash, resolution_nano, bucket_nano). Compact
// recomputes a bucket wholesale from its inputs each run, so the conflict action
// replaces every summary column rather than trying to merge in SQL.
//
// upsertRollupSQL constructs the upsert SQL of a single rollup unit, and its key is
// (metric_name, entity_id, tags_hash, resolution_nano, bucket_nano).Compact
// Each time a bucket is recalculated from the input as a whole, so conflicting actions replace each summary column,
// Instead of trying to merge in SQL.
func (d sqliteDialect) upsertRollupSQL(t tables) string {
	return buildUpsertRollupSQL(t.rollups, d, sqliteRollupConflict)
}

// sqliteRollupConflict is the SQLite conflict clause for replacing rollup cells.
//
// sqliteRollupConflict is the conflict handling clause that SQLite uses to replace the rollup unit.
const sqliteRollupConflict = `ON CONFLICT(metric_name, entity_id, tags_hash, resolution_nano, bucket_nano) DO UPDATE SET
	tags = excluded.tags,
	count = excluded.count, sum = excluded.sum, sum_sq = excluded.sum_sq,
	min_val = excluded.min_val, max_val = excluded.max_val,
	first_val = excluded.first_val, first_ts = excluded.first_ts,
	last_val = excluded.last_val, last_ts = excluded.last_ts,
	digest = excluded.digest, created_at = excluded.created_at`

// buildUpsertRollupSQL builds a single-row rollup upsert statement.
//
// buildUpsertRollupSQL Constructs a single-row rollup upsert SQL.
func buildUpsertRollupSQL(table string, d dialect, conflict string) string {
	ph := make([]string, rollupColumnCount)
	for i := 0; i < rollupColumnCount; i++ {
		ph[i] = d.placeholder(i + 1)
	}
	return fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s) %s",
		table, rollupColumns, strings.Join(ph, ", "), conflict)
}
