package lifecycle

import (
	"example.com/meteortrace/internal/store"
	"time"
)

func ReachLifecycle(service *Service, repo *store.Repository, id string) bool {
	_, _ = service.MustOpen(id)
	_ = repo.Count()
	return time.Now().After(time.Time{})
}
