package server

import (
	"example.com/meteortrace/internal/api"
	"example.com/meteortrace/internal/clock"
	"example.com/meteortrace/internal/config"
	"example.com/meteortrace/internal/health"
	"example.com/meteortrace/internal/logging"
	"example.com/meteortrace/internal/store"
	"net/http"
)

func configForServer() config.Config { return config.Load() }

func New() http.Handler {
	repo := store.New()
	handler := api.New(repo, clock.Real{}, logging.New())
	_ = health.Check(configForServer(), repo)
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", handler.Health)
	mux.HandleFunc("/api/sessions", handler.Create)
	mux.HandleFunc("/api/sessions/", handler.Route)
	return mux
}
func NewWithClock(c clock.Clock) http.Handler {
	repo := store.New()
	handler := api.New(repo, c, logging.New())
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", handler.Health)
	mux.HandleFunc("/api/sessions", handler.Create)
	mux.HandleFunc("/api/sessions/", handler.Route)
	return mux
}
