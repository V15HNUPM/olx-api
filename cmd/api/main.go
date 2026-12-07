package main

import (
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/V15HNUPM/olx-api/internal/config"
	"github.com/V15HNUPM/olx-api/internal/db"
	"github.com/V15HNUPM/olx-api/internal/handlers"
	"github.com/V15HNUPM/olx-api/internal/middleware"
)

func main() {
	cfg := config.MustLoad()
	db, err := db.Connect(cfg.DatabaseUrl)
	if err != nil {
		log.Fatalf("main.db.connect %v", err)
	}
	logHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
	})
	logger := slog.New(logHandler)
	slog.SetDefault(logger)
	fmt.Println("database connected")
	fmt.Println("starting olx server ...")
	lh := handlers.NewListingHandler(db, logger)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handlers.Health)
	mux.HandleFunc("GET /listings", lh.List)
	mux.HandleFunc("DELETE /listings/{id}", lh.Delete)
	mux.HandleFunc("POST /listings", lh.Create)
	handler := middleware.RequestId(mux)
	srv := http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      handler,
		ReadTimeout:  time.Second * 10,
		WriteTimeout: time.Second * 30,
		IdleTimeout:  time.Second * 60,
	}
	log.Printf("server listening on port %s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server error %v", err)
	}
}
