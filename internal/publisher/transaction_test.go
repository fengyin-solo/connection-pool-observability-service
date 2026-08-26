package publisher

import (
	"reflect"
	"testing"

	"connpool/internal/txrepo"
)

func TestReadyEventAppearsOnlyAfterCommittedRetry(t *testing.T) {
	repo := &txrepo.Repo{Failures: 1}
	service := &Service{Repo: repo}
	if err := service.Apply("pool-a"); err != nil {
		t.Fatalf("second commit should complete the pool update, got %v", err)
	}
	if repo.Writes != 1 {
		t.Fatalf("pool update reported success with %d committed writes", repo.Writes)
	}
	if !reflect.DeepEqual(service.Events, []string{"pool-ready:pool-a"}) {
		t.Fatalf("pool-ready event was published outside the committed attempt: %v", service.Events)
	}
}
