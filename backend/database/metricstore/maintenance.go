package metricstore

import (
	"context"
	"errors"
	"fmt"

	"github.com/komari-monitor/komari/pkg/metric"
)

var ErrStoreNotInitialized = errors.New("metric store not initialized")

// StorageInfo describes the physical storage owned by the active metric store.
type StorageInfo struct {
	Driver metric.Driver
	Action metric.MaintenanceAction
	Size   int64
	Files  *metric.SQLiteFileSizes
}

// MaintenanceResult keeps measurement failures separate from the maintenance error.
type MaintenanceResult struct {
	Driver          metric.Driver
	Action          metric.MaintenanceAction
	Before          int64
	After           int64
	BeforeSizeError error
	AfterSizeError  error
}

// InspectStorage reads physical storage information while preventing a store
// close from closing the active connection underneath the query.
func InspectStorage(ctx context.Context) (StorageInfo, error) {
	if err := storeOperations.AcquireShared(ctx); err != nil {
		return StorageInfo{}, fmt.Errorf("wait for metric store operations before inspection: %w", err)
	}
	defer storeOperations.ReleaseShared()

	storeMu.RLock()
	activeStore := store
	storeMu.RUnlock()
	if activeStore == nil {
		return StorageInfo{}, ErrStoreNotInitialized
	}

	info := StorageInfo{
		Driver: activeStore.Driver(),
		Action: activeStore.MaintenanceAction(),
	}
	files, err := activeStore.SQLiteFiles(ctx)
	info.Size = files.Total()
	if err == nil {
		info.Files = &files
	}
	return info, err
}

// ReclaimSpace performs the driver-specific physical maintenance operation.
// It queues for the exclusive operation lock so a user-triggered reclaim waits
// for the active write or compaction step and prevents later shared work from
// starving the maintenance request.
func ReclaimSpace(ctx context.Context) (MaintenanceResult, error) {
	if err := storeOperations.Acquire(ctx); err != nil {
		return MaintenanceResult{}, fmt.Errorf("wait for metric store operations before maintenance: %w", err)
	}
	defer storeOperations.Release()

	storeMu.RLock()
	activeStore := store
	storeMu.RUnlock()
	if activeStore == nil {
		return MaintenanceResult{}, ErrStoreNotInitialized
	}

	result := MaintenanceResult{
		Driver: activeStore.Driver(),
		Action: activeStore.MaintenanceAction(),
	}
	result.Before, result.BeforeSizeError = activeStore.StorageSize(ctx)
	maintenanceErr := activeStore.ReclaimSpace(ctx)
	result.After, result.AfterSizeError = activeStore.StorageSize(ctx)
	return result, maintenanceErr
}
