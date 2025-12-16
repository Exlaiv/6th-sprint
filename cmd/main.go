package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	logger := log.New(os.Stdout, "SERVER: ", log.Ldate|log.Ltime)

	srv := server.NewServer(logger)

	if err := srv.Start(); err != nil {
		logger.Fatal("Server failed to start:", err)
	}
}
