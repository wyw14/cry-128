package api

import (
	"encoding/json"
	"errors"
	"github.com/go-chi/chi/v5"
	"github.com/wyw14/metrosmoke/internal/service"
	"net/http"
)

func NewRouter(runtime *service.Runtime) http.Handler {
	router := chi.NewRouter()
	RegisterIncidentEndpoints(router, runtime)
	router.Get("/api/operations", runtime.Operations)
	router.Get("/api/equipment", runtime.Equipment)
	router.Get("/api/interlocks", runtime.Interlocks)
	router.Get("/api/incidents", runtime.Incidents)
	router.Get("/api/probe", func(w http.ResponseWriter, _ *http.Request) { WriteJSON(w, runtime.Readiness()) })
	router.Get("/api/probe/deep", func(w http.ResponseWriter, _ *http.Request) { WriteJSON(w, runtime.DeepAudit()) })
	router.Post("/api/probe/accepted", func(w http.ResponseWriter, _ *http.Request) { Accepted(w) })
	router.Post("/api/probe/failure", func(w http.ResponseWriter, _ *http.Request) { Failure(w, errors.New("probe failure")) })
	router.Handle("/web/*", http.StripPrefix("/web/", http.FileServer(http.Dir("web"))))
	return router
}

func WriteJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}
