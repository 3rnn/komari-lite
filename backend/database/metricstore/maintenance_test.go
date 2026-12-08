package metricstore

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/komari-monitor/komari/pkg/metric"
)

func TestInspectAndReclaimStorage(t *testing.T) {
	ctx := context.Background()
	s, err := metric.Open(ctx, metric.SQLite(":memory:"))
	if err != nil {
		t.Fatalf("open metric store: %v", err)
	}
	installTestStore(t, s)

	info, err := InspectStorage(ctx)
	if err != nil {
		t.Fatalf("inspect storage: %v", err)
	}
	if info.Driver != metric.DriverSQLite || info.Action != metric.MaintenanceVacuum {
		t.Fatalf("unexpected storage info: %#v", info)
	}
	if info.Size != 0 {
		t.Fatalf("in-memory storage size = %d, want 0", info.Size)
	}
	if info.Files == nil || info.Files.Total() != 0 {
		t.Fatalf("in-memory SQLite file breakdown = %#v, want zero-valued details", info.Files)
	}

	result, err := ReclaimSpace(ctx)
	if err != nil {
		t.Fatalf("reclaim space: %v", err)
	}
	if result.Driver != metric.DriverSQLite || result.Action != metric.MaintenanceVacuum {
		t.Fatalf("unexpected maintenance result: %#v", result)
	}
	if result.BeforeSizeError != nil || result.AfterSizeError != nil {
		t.Fatalf("unexpected size errors: before=%v after=%v", result.BeforeSizeError, result.AfterSizeError)
	}
}

func TestReclaimSpaceWaitsForActiveStoreWork(t *testing.T) {
	s, err := metric.Open(context.Background(), metric.SQLite(":memory:"))
	if err != nil {
		t.Fatalf("open metric store: %v", err)
	}
	installTestStore(t, s)

	if err := storeOperations.AcquireShared(context.Background()); err != nil {
		t.Fatalf("acquire shared store operation gate: %v", err)
	}
	type reclaimResult struct {
		result MaintenanceResult
		err    error
	}
	done := make(chan reclaimResult, 1)
	go func() {
		result, err := ReclaimSpace(context.Background())
		done <- reclaimResult{result: result, err: err}
	}()
	select {
	case outcome := <-done:
		storeOperations.ReleaseShared()
		t.Fatalf("reclaim returned before active work finished: result=%#v err=%v", outcome.result, outcome.err)
	case <-time.After(20 * time.Millisecond):
	}
	storeOperations.ReleaseShared()
	select {
	case outcome := <-done:
		if outcome.err != nil {
			t.Fatalf("queued reclaim failed: %v", outcome.err)
		}
		if outcome.result.Driver != metric.DriverSQLite || outcome.result.Action != metric.MaintenanceVacuum {
			t.Fatalf("unexpected queued reclaim result: %#v", outcome.result)
		}
	case <-time.After(time.Second):
		t.Fatal("queued reclaim did not run after active work finished")
	}

	compactCtx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if _, err := Compact(compactCtx, time.Now()); err != nil {
		t.Fatalf("compact should not wait for report writes: %v", err)
	}
	if !compactOperations.TryAcquire() {
		t.Fatal("acquire compact operation gate")
	}
	defer compactOperations.Release()
	if _, err := Compact(context.Background(), time.Now()); !errors.Is(err, ErrCompactInProgress) {
		t.Fatalf("overlapping compact error = %v, want %v", err, ErrCompactInProgress)
	}
	if _, _, err := CompactStep(context.Background(), time.Now()); !errors.Is(err, ErrCompactInProgress) {
		t.Fatalf("overlapping compact step error = %v, want %v", err, ErrCompactInProgress)
	}
}

func TestReclaimSpaceWaitRespectsContext(t *testing.T) {
	s, err := metric.Open(context.Background(), metric.SQLite(":memory:"))
	if err != nil {
		t.Fatalf("open metric store: %v", err)
	}
	installTestStore(t, s)

	if err := storeOperations.AcquireShared(context.Background()); err != nil {
		t.Fatalf("acquire shared store operation gate: %v", err)
	}
	defer storeOperations.ReleaseShared()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := ReclaimSpace(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("reclaim wait error = %v, want %v", err, context.DeadlineExceeded)
	}
}

func TestInspectStorageRequiresInitializedStore(t *testing.T) {
	storeMu.Lock()
	previous := store
	store = nil
	storeMu.Unlock()
	t.Cleanup(func() {
		storeMu.Lock()
		store = previous
		storeMu.Unlock()
	})

	if _, err := InspectStorage(context.Background()); !errors.Is(err, ErrStoreNotInitialized) {
		t.Fatalf("inspect error = %v, want %v", err, ErrStoreNotInitialized)
	}
}

func TestStoreOperationWaitsRespectContext(t *testing.T) {
	if !storeOperations.TryAcquire() {
		t.Fatal("acquire store operation gate")
	}
	defer storeOperations.Release()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := InspectStorage(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("inspect error = %v, want context canceled", err)
	}
	if err := CloseStoreContext(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("close error = %v, want context canceled", err)
	}
}

func installTestStore(t *testing.T, s *metric.Store) {
	t.Helper()
	storeMu.Lock()
	previous := store
	store = s
	storeMu.Unlock()
	t.Cleanup(func() {
		storeMu.Lock()
		store = previous
		storeMu.Unlock()
		_ = s.Close()
	})
}
