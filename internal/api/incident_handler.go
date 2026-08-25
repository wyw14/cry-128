package api

import (
	"github.com/wyw14/metrosmoke/internal/service"
	"net/http"
)

func RegisterIncidentEndpoints(router interface {
	Get(string, http.HandlerFunc)
}, runtime *service.Runtime) {
	router.Get("/healthz", runtime.Health)
}
