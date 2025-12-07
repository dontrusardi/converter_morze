package server

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

type Server struct {
	Logger *log.Logger
	HTTPServer *http.Server
}

func CreateRout(logger *log.Logger) *Server {

	mux := http.NewServeMux()

	mux.HandleFunc("/", handlers.ReturnHandler)
	mux.HandleFunc("/upload", handlers.ConversionHandler)

	serv := &http.Server{
		Addr: ":8080",
		Handler: mux,
		ErrorLog: logger,
		ReadTimeout: 5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout: 15 * time.Second,
	}
	return &Server{
		Logger: logger,
		HTTPServer: serv,
	}

}

func main() {
	logger := log.New(os.Stdout, "http", log.LstdFlags)

	serv := CreateRout(logger)

	if err := serv.HTTPServer.ListenAndServe(); err != nil {
		logger.Fatalf("could not listen on :8080 %v\n", err)
	}

}

