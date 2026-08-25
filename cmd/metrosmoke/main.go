package main

import (
	"github.com/wyw14/metrosmoke/internal/api"
	"github.com/wyw14/metrosmoke/internal/service"
	"log"
	"net/http"
	"os"
)

func main() {
	path := os.Getenv("METROSMOKE_JOURNAL")
	runtime := service.NewRuntime(path)
	if err := runtime.Recover(); err != nil {
		log.Fatal(err)
	}
	address := os.Getenv("METROSMOKE_ADDR")
	if address == "" {
		address = "127.0.0.1:21228"
	}
	server := &http.Server{Addr: address, Handler: api.NewRouter(runtime)}
	log.Printf("metrosmoke listening on %s", address)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
