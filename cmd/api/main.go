package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/V15HNUPM/olx-api/internal/config"
	"github.com/V15HNUPM/olx-api/internal/db"
	"github.com/V15HNUPM/olx-api/internal/handlers"
)

func main() {
	cfg := config.MustLoad()
	db, err := db.Connect(cfg.DatabaseUrl)
	if err != nil {
		log.Fatalf("main.db.connect %v", err)
	}
	fmt.Println("database connected")
	fmt.Println("starting olx server ...")
	lh := handlers.NewListingHandler(db)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handlers.Health)
	mux.HandleFunc("GET /listings", lh.List)
	mux.HandleFunc("DELETE /listings/{id}", lh.Delete)
	srv := http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      mux,
		ReadTimeout:  time.Second * 10,
		WriteTimeout: time.Second * 30,
		IdleTimeout:  time.Second * 60,
	}
	log.Printf("server listening on port %s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server error %v", err)
	}
}
