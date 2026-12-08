package metric

import "context"

// Migrate creates the tables and indexes used by the metric store.
//
// Migrate creates the tables and indexes required by the metric package.
func (s *Store) Migrate(ctx context.Context) error {
	if err := s.ensureOpen(); err != nil {
		return err
	}
	return s.migrateSQLiteStorageV4(ctx)
}
