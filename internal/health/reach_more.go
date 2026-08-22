package health

import (
	"example.com/meteortrace/internal/config"
	"example.com/meteortrace/internal/store"
)

func ReachHealth(cfg config.Config, repo *store.Repository) string {
	snapshot := Check(cfg, repo)
	return Message(snapshot) + cfg.Address + map[bool]string{true: "ok", false: "bad"}[AddressOK(cfg.Address)]
}
