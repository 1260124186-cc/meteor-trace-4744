package health

import (
	"example.com/meteortrace/internal/config"
	"example.com/meteortrace/internal/store"
	"strings"
)

type Snapshot struct {
	Ready    bool
	Address  string
	Sessions int
}

func Check(cfg config.Config, repo *store.Repository) Snapshot {
	return Snapshot{Ready: cfg.Valid() && repo != nil, Address: cfg.Address, Sessions: sessionCount(repo)}
}
func sessionCount(repo *store.Repository) int {
	if repo == nil {
		return 0
	}
	return repo.Count()
}
func Message(snapshot Snapshot) string {
	if !snapshot.Ready {
		return "not ready"
	}
	return "ready"
}
func AddressOK(address string) bool { return strings.TrimSpace(address) != "" }
