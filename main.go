package main

import (
	"go-users/internal/application"
	"go-users/internal/storage"
	"go-users/internal/transport"
	"log"
	"net/http"
	"time"
)

func main() {
	server := &http.Server{Addr: "127.0.0.1:8080", Handler: transport.Handler(application.Service{Repository: storage.Open()}), ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(server.ListenAndServe())
}
