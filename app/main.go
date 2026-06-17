package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	_ "github.com/jackc/pgx/v5/stdlib"

	"masterslave/internal/config"
	"masterslave/internal/db"
	"masterslave/internal/handlers"
)

func openDB(dsn string, cfg *config.Config) *sql.DB {
	conn, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatalf("failed to open database: %s: %v", dsn, err)
	}
	conn.SetMaxOpenConns(cfg.MaxOpenConns)
	conn.SetMaxIdleConns(cfg.MaxIdleConns)
	conn.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	return conn
}

func main() {
	cfg := config.Load()

	master := openDB(cfg.MasterDSN, &cfg)
	slave1 := openDB(cfg.Slave1DSN, &cfg)
	slave2 := openDB(cfg.Slave2DSN, &cfg)

	router := db.New(master, []*sql.DB{slave1, slave2})
	handler := handlers.NewHandler(router)

	r := mux.NewRouter()
	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/items", handler.CreateItem).Methods("POST")
	api.HandleFunc("/items", handler.ListItems).Methods("GET")
	api.HandleFunc("/health", handler.Health).Methods("GET")

	addr := fmt.Sprintf(":%s", cfg.HTTPPort)
	srv := &http.Server{
		Addr:    addr,
		Handler: r,
	}

	go func() {
		log.Printf("server starting on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("server forced to shutdown: %v", err)
	}

	log.Println("server exited")
}
