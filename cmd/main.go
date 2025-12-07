package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {

	logger := log.New(os.Stdout, "http", log.LstdFlags)

	srv := server.CreateRout(logger)

	if err := srv.HTTPServer.ListenAndServe(); err != nil {
		logger.Fatalf("could not listen on :8080 %v\n", err)
	}
}
