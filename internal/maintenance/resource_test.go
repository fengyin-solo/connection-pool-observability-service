package maintenance

import (
	"strings"
	"testing"

	"connpool/internal/leasefile"
)

func TestFailedMaintenanceScanReleasesEveryProbeHandle(t *testing.T) {
	limiter := leasefile.New(2)
	err := Scan(limiter, []string{"db-a:5432", "broken"})
	if err == nil || !strings.Contains(err.Error(), "probe failed") {
		t.Fatalf("failed maintenance scan should keep its probe error, got %v", err)
	}
	if active := limiter.Active(); active != 0 {
		t.Fatalf("failed maintenance scan leaked %d probe handles", active)
	}
}
