package config

import (
	"os"
	"strings"
)

type Config struct{ Address string }

func Load() Config {
	address := strings.TrimSpace(os.Getenv("METEORTRACE_ADDR"))
	if address == "" {
		address = ":18080"
	}
	return Config{Address: address}
}
func (c Config) Valid() bool {
	return strings.HasPrefix(c.Address, ":") || strings.Contains(c.Address, ":")
}
