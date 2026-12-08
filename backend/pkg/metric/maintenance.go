package metric

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"os"
)

// MaintenanceAction identifies the backend-specific operation used to reclaim
// physical database space.
//
// MaintenanceAction represents a backend-specific operation used when reclaiming physical space in a database.
type MaintenanceAction string

const (
	// MaintenanceVacuum is SQLite's VACUUM operation.
	MaintenanceVacuum MaintenanceAction = "vacuum"
)

const (
	sqliteCheckpointSQL = "PRAGMA wal_checkpoint(TRUNCATE)"
	sqliteVacuumSQL     = "VACUUM"
	sqliteOptimizeSQL   = "PRAGMA optimize"
)

// SQLiteFileSizes separates retained database pages from WAL/SHM runtime
// sidecars so callers can present stable data size and transient disk usage.
type SQLiteFileSizes struct {
	Database int64
	WAL      int64
	SHM      int64
}

func (sizes SQLiteFileSizes) Total() int64 {
	return sizes.Database + sizes.WAL + sizes.SHM
}

// Driver returns the Store's configured database backend.
//
// Driver Returns the database backend configured by the Store.
func (s *Store) Driver() Driver {
	return s.cfg.Driver
}

// MaintenanceAction returns the physical-space reclamation operation used by
// the Store's backend.
//
// MaintenanceAction Returns the operation used by the current backend to reclaim physical space.
func (s *Store) MaintenanceAction() MaintenanceAction {
	return MaintenanceVacuum
}

// StorageSize returns the physical bytes occupied by this Store: the main
// database, WAL, and shared-memory files.
func (s *Store) StorageSize(ctx context.Context) (int64, error) {
	s.maintenanceMu.RLock()
	defer s.maintenanceMu.RUnlock()

	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed || s.db == nil {
		return 0, ErrClosed
	}

	files, err := s.sqliteFileSizes(ctx)
	return files.Total(), err
}

// SQLiteFiles returns the local SQLite database and sidecar sizes. In-memory
// databases return zero-valued files.
func (s *Store) SQLiteFiles(ctx context.Context) (SQLiteFileSizes, error) {
	s.maintenanceMu.RLock()
	defer s.maintenanceMu.RUnlock()

	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed || s.db == nil {
		return SQLiteFileSizes{}, ErrClosed
	}
	return s.sqliteFileSizes(ctx)
}

// CheckpointWAL copies committed SQLite WAL pages into the main database and
// truncates the sidecar without rewriting the database.
func (s *Store) CheckpointWAL(ctx context.Context) error {
	s.maintenanceMu.Lock()
	defer s.maintenanceMu.Unlock()

	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed || s.db == nil {
		return ErrClosed
	}
	return sqliteCheckpoint(ctx, s.db)
}

// ReclaimSpace performs the backend-specific blocking operation that returns
// unused database pages to the filesystem. It serializes against other
// maintenance calls and keeps Close from closing the pool mid-operation.
//
// ReclaimSpace performs backend-specific blocking space reclamation operations. This method will be called with other maintenance
// Execute serially and prevent Close from closing the connection pool during the operation.
func (s *Store) ReclaimSpace(ctx context.Context) error {
	s.maintenanceMu.Lock()
	defer s.maintenanceMu.Unlock()

	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed || s.db == nil {
		return ErrClosed
	}
	if _, err := s.cleanupOrphanedMetricData(ctx); err != nil {
		return err
	}
	if s.sqliteStorageV4 {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("metric: begin SQLite V4 reclaim seal: %w", err)
		}
		defer func() { _ = tx.Rollback() }()
		if _, err := s.sealSQLiteV4PointsTx(ctx, tx, "", math.MaxInt64, 0, 0); err != nil {
			return fmt.Errorf("metric: seal SQLite V4 points before reclaim: %w", err)
		}
		if _, err := s.sealAllSQLiteV4RollupsTx(ctx, tx, 0, 0); err != nil {
			return fmt.Errorf("metric: seal SQLite V4 rollups before reclaim: %w", err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("metric: commit SQLite V4 reclaim seal: %w", err)
		}
	}

	if err := sqliteCheckpoint(ctx, s.db); err != nil {
		return err
	}
	if _, err := s.db.ExecContext(ctx, sqliteVacuumSQL); err != nil {
		return fmt.Errorf("metric: vacuum sqlite database: %w", err)
	}
	// VACUUM and optimize can populate the WAL. Checkpoint around optimize so
	// the reported physical size reflects the completed reclamation.
	if err := sqliteCheckpoint(ctx, s.db); err != nil {
		return err
	}
	if err := optimizeSQLite(ctx, s.db); err != nil {
		return err
	}
	return sqliteCheckpoint(ctx, s.db)
}

// cleanupOrphanedMetricData removes rows whose metric definition no longer
// exists. It runs immediately before an explicit space-reclaim operation so
// the physical rewrite returns the freed pages to the filesystem in the same
// maintenance window.
func (s *Store) cleanupOrphanedMetricData(ctx context.Context) (int64, error) {
	if s.sqliteStorageV4 {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return 0, err
		}
		defer func() { _ = tx.Rollback() }()
		rows, err := tx.QueryContext(ctx, fmt.Sprintf(
			`SELECT DISTINCT s.metric_name FROM %s s
			 WHERE NOT EXISTS (SELECT 1 FROM %s d WHERE d.name = s.metric_name)`,
			s.tables.series, s.tables.definitions,
		))
		if err != nil {
			return 0, err
		}
		var orphanMetrics []string
		for rows.Next() {
			var metricName string
			if err := rows.Scan(&metricName); err != nil {
				_ = rows.Close()
				return 0, err
			}
			orphanMetrics = append(orphanMetrics, metricName)
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return 0, err
		}
		if err := rows.Close(); err != nil {
			return 0, err
		}
		var deleted int64
		for _, metricName := range orphanMetrics {
			count, err := s.deleteSQLiteV4PointsTx(ctx, tx, Query{MetricName: metricName}, nil)
			if err != nil {
				return deleted, err
			}
			deleted += count
			count, err = s.deleteSQLiteV4RollupsTx(ctx, tx, Query{MetricName: metricName}, nil, nil)
			if err != nil {
				return deleted, err
			}
			deleted += count
		}
		for _, table := range []string{s.tables.watermarks} {
			where := fmt.Sprintf(`NOT EXISTS (SELECT 1 FROM %s WHERE %s.name = %s.metric_name)`,
				s.tables.definitions, s.tables.definitions, table)
			count, err := s.deleteRows(ctx, tx, table, where)
			if err != nil {
				return deleted, fmt.Errorf("metric: delete orphaned rows from %s: %w", table, err)
			}
			deleted += count
		}
		if err := s.pruneUnusedSQLiteSeries(ctx, tx); err != nil {
			return deleted, fmt.Errorf("metric: delete orphaned SQLite series: %w", err)
		}
		if err := tx.Commit(); err != nil {
			return deleted, err
		}
		return deleted, nil
	}
	var deleted int64
	for _, table := range []string{s.tables.points, s.tables.rollups, s.tables.watermarks} {
		if table == "" {
			continue
		}
		where := fmt.Sprintf(`NOT EXISTS (SELECT 1 FROM %s WHERE %s.name = %s.metric_name)`,
			s.tables.definitions, s.tables.definitions, table)
		count, err := s.deleteRows(ctx, s.db, table, where)
		if err != nil {
			return deleted, fmt.Errorf("metric: delete orphaned rows from %s: %w", table, err)
		}
		deleted += count
	}
	if err := s.pruneUnusedSQLiteSeries(ctx, s.db); err != nil {
		return deleted, fmt.Errorf("metric: delete orphaned SQLite series: %w", err)
	}
	return deleted, nil
}

func (s *Store) sqliteStorageSize(ctx context.Context) (int64, error) {
	files, err := s.sqliteFileSizes(ctx)
	return files.Total(), err
}

func (s *Store) sqliteFileSizes(ctx context.Context) (SQLiteFileSizes, error) {
	rows, err := s.db.QueryContext(ctx, "PRAGMA database_list")
	if err != nil {
		return SQLiteFileSizes{}, fmt.Errorf("metric: list sqlite databases: %w", err)
	}

	var path string
	for rows.Next() {
		var sequence int
		var name, file string
		if err := rows.Scan(&sequence, &name, &file); err != nil {
			_ = rows.Close()
			return SQLiteFileSizes{}, fmt.Errorf("metric: scan sqlite database path: %w", err)
		}
		if name == "main" {
			path = file
		}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return SQLiteFileSizes{}, fmt.Errorf("metric: list sqlite databases: %w", err)
	}
	if err := rows.Close(); err != nil {
		return SQLiteFileSizes{}, fmt.Errorf("metric: close sqlite database list: %w", err)
	}
	if path == "" {
		// SQLite reports an empty path for in-memory databases.
		return SQLiteFileSizes{}, nil
	}

	var sizes SQLiteFileSizes
	for _, suffix := range []string{"", "-wal", "-shm"} {
		name := path + suffix
		info, err := os.Stat(name)
		switch {
		case err == nil:
			switch suffix {
			case "":
				sizes.Database = info.Size()
			case "-wal":
				sizes.WAL = info.Size()
			case "-shm":
				sizes.SHM = info.Size()
			}
		case errors.Is(err, os.ErrNotExist):
		default:
			return SQLiteFileSizes{}, fmt.Errorf("metric: stat sqlite storage file %q: %w", name, err)
		}
	}
	return sizes, nil
}

func sqliteCheckpoint(ctx context.Context, db *sql.DB) error {
	var busy, logFrames, checkpointedFrames int
	if err := db.QueryRowContext(ctx, sqliteCheckpointSQL).Scan(&busy, &logFrames, &checkpointedFrames); err != nil {
		return fmt.Errorf("metric: checkpoint sqlite WAL: %w", err)
	}
	if busy != 0 {
		return fmt.Errorf("metric: checkpoint sqlite WAL: database is busy (%d log frames, %d checkpointed)", logFrames, checkpointedFrames)
	}
	return nil
}

func optimizeSQLite(ctx context.Context, db *sql.DB) error {
	if _, err := db.ExecContext(ctx, sqliteOptimizeSQL); err != nil {
		return fmt.Errorf("metric: optimize sqlite query planner: %w", err)
	}
	return nil
}
