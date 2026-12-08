package metric

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSQLiteStorageSizeAndReclaimSpace(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	store, err := Open(ctx, SQLiteInDir(dir, WithSQLiteWALAutoCheckpoint(1_000_000)))
	if err != nil {
		t.Fatalf("open sqlite store: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })

	if got := store.Driver(); got != DriverSQLite {
		t.Fatalf("Driver() = %q, want %q", got, DriverSQLite)
	}
	if got := store.MaintenanceAction(); got != MaintenanceVacuum {
		t.Fatalf("MaintenanceAction() = %q, want %q", got, MaintenanceVacuum)
	}

	if _, err := store.db.ExecContext(ctx, `CREATE TABLE reclaim_fixture (payload BLOB NOT NULL)`); err != nil {
		t.Fatalf("create reclaim fixture: %v", err)
	}
	if _, err := store.db.ExecContext(ctx, `INSERT INTO reclaim_fixture (payload) VALUES (zeroblob(4194304))`); err != nil {
		t.Fatalf("populate reclaim fixture: %v", err)
	}
	if _, err := store.db.ExecContext(ctx, `DROP TABLE reclaim_fixture`); err != nil {
		t.Fatalf("drop reclaim fixture: %v", err)
	}

	before, err := store.StorageSize(ctx)
	if err != nil {
		t.Fatalf("storage size before reclaim: %v", err)
	}
	path := filepath.Join(dir, "metrics.db")
	if want := sqliteFileSetSize(t, path); before != want {
		t.Fatalf("StorageSize() = %d, file sum = %d", before, want)
	}
	files, err := store.SQLiteFiles(ctx)
	if err != nil {
		t.Fatalf("SQLiteFiles() before reclaim: %v", err)
	}
	if files.Database == 0 || files.WAL == 0 || files.Total() != before {
		t.Fatalf("unexpected SQLite file breakdown: %#v (total %d)", files, before)
	}

	if err := store.ReclaimSpace(ctx); err != nil {
		t.Fatalf("reclaim sqlite space: %v", err)
	}
	after, err := store.StorageSize(ctx)
	if err != nil {
		t.Fatalf("storage size after reclaim: %v", err)
	}
	if want := sqliteFileSetSize(t, path); after != want {
		t.Fatalf("StorageSize() after reclaim = %d, file sum = %d", after, want)
	}
	if after >= before {
		t.Fatalf("reclaim did not reduce physical storage: before=%d after=%d", before, after)
	}
	afterFiles, err := store.SQLiteFiles(ctx)
	if err != nil {
		t.Fatalf("SQLiteFiles() after reclaim: %v", err)
	}
	if afterFiles.WAL != 0 {
		t.Fatalf("WAL size after reclaim and optimize = %d, want 0", afterFiles.WAL)
	}
	if err := store.Ping(ctx); err != nil {
		t.Fatalf("store unusable after reclaim: %v", err)
	}

	if err := store.Close(); err != nil {
		t.Fatalf("close store: %v", err)
	}
	if _, err := store.StorageSize(ctx); !errors.Is(err, ErrClosed) {
		t.Fatalf("StorageSize() after Close error = %v, want ErrClosed", err)
	}
	if err := store.ReclaimSpace(ctx); !errors.Is(err, ErrClosed) {
		t.Fatalf("ReclaimSpace() after Close error = %v, want ErrClosed", err)
	}
	if err := store.CheckpointWAL(ctx); !errors.Is(err, ErrClosed) {
		t.Fatalf("CheckpointWAL() after Close error = %v, want ErrClosed", err)
	}
}

func TestSQLiteCheckpointWALTruncatesSidecarWithoutVacuum(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	store, err := Open(ctx, SQLiteInDir(dir, WithSQLiteWALAutoCheckpoint(1_000_000)))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.db.ExecContext(ctx, `CREATE TABLE checkpoint_fixture (payload BLOB NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.ExecContext(ctx, `INSERT INTO checkpoint_fixture (payload) VALUES (zeroblob(4194304))`); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "metrics.db")
	walPath := path + "-wal"
	before, err := os.Stat(walPath)
	if err != nil {
		t.Fatal(err)
	}
	if before.Size() < 4*1024*1024 {
		t.Fatalf("WAL size before checkpoint = %d, want at least 4 MiB", before.Size())
	}
	if err := store.CheckpointWAL(ctx); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(walPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	if err == nil && after.Size() != 0 {
		t.Fatalf("WAL size after checkpoint = %d, want 0", after.Size())
	}
	var payloadBytes int
	if err := store.db.QueryRowContext(ctx, `SELECT length(payload) FROM checkpoint_fixture`).Scan(&payloadBytes); err != nil {
		t.Fatal(err)
	}
	if payloadBytes != 4194304 {
		t.Fatalf("checkpoint payload bytes = %d, want 4194304", payloadBytes)
	}
}

func TestCleanupOrphanedMetricData(t *testing.T) {
	ctx := context.Background()
	store := newMemStore(t)
	if err := store.CreateMetric(ctx, Definition{Name: "known", Type: TypeGauge, RetentionDays: 1}); err != nil {
		t.Fatalf("create known definition: %v", err)
	}
	if err := store.writeBatch(ctx, store.db, []Point{{
		MetricName: "orphan", EntityID: "node-1", Timestamp: time.Now().UTC(), Value: 1,
	}}); err != nil {
		t.Fatalf("seed orphan point: %v", err)
	}
	if _, err := store.db.ExecContext(ctx, fmt.Sprintf(
		`INSERT INTO %s (metric_name, entity_id, tags_hash, tags, resolution_nano, bucket_nano, count, sum, sum_sq, min_val, max_val, first_val, first_ts, last_val, last_ts, digest, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		store.tables.rollups,
	), "orphan", "node-1", "", "{}", int64(time.Minute), time.Now().UTC().UnixNano(), 1, 1, 1, 1, 1, 1, time.Now().UTC().UnixNano(), 1, time.Now().UTC().UnixNano(), []byte{}, time.Now().UTC().UnixNano()); err != nil {
		t.Fatalf("seed orphan rollup: %v", err)
	}
	if _, err := store.db.ExecContext(ctx, fmt.Sprintf(
		`INSERT INTO %s (metric_name, watermark_nano, updated_at) VALUES (?, ?, ?)`, store.tables.watermarks,
	), "orphan", time.Now().UTC().UnixNano(), time.Now().UTC().UnixNano()); err != nil {
		t.Fatalf("seed orphan watermark: %v", err)
	}

	deleted, err := store.cleanupOrphanedMetricData(ctx)
	if err != nil {
		t.Fatalf("clean orphaned metric data: %v", err)
	}
	if deleted != 3 {
		t.Fatalf("deleted rows = %d, want 3", deleted)
	}
	for _, table := range []string{store.tables.points, store.tables.rollups, store.tables.watermarks} {
		var count int
		if err := store.db.QueryRowContext(ctx, fmt.Sprintf(`SELECT COUNT(*) FROM %s WHERE metric_name = ?`, table), "orphan").Scan(&count); err != nil {
			t.Fatalf("count orphan rows in %s: %v", table, err)
		}
		if count != 0 {
			t.Fatalf("orphan rows remain in %s: %d", table, count)
		}
	}
}

func sqliteFileSetSize(t *testing.T, path string) int64 {
	t.Helper()
	var size int64
	for _, name := range []string{path, path + "-wal", path + "-shm"} {
		info, err := os.Stat(name)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			t.Fatalf("stat %q: %v", name, err)
		}
		size += info.Size()
	}
	return size
}
