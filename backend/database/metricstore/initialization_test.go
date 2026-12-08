package metricstore

import (
	"strings"
	"testing"
)

func TestBuildMetricConfigRejectsExternalDrivers(t *testing.T) {
	for _, driver := range []string{"mysql", "postgresql", "postgres", " PostgreSQL "} {
		_, err := buildMetricConfig(&MetricStoreConfig{
			Driver: driver,
			DSN:    "user:pass@tcp(localhost:3306)/komari",
		}, false)
		if err == nil || !strings.Contains(err.Error(), "no longer supported") {
			t.Fatalf("driver %q: error = %v, want unsupported external metric database", driver, err)
		}
	}
}
