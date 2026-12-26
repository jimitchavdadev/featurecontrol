package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://featurecontrol:featurecontrol_dev_password@127.0.0.1:16206/featurecontrol?sslmode=disable"
	}
	port := os.Getenv("API_PORT")
	if port == "" {
		port = "14806"
	}
	cors := os.Getenv("CORS_ORIGIN")
	if cors == "" {
		cors = "http://127.0.0.1:13806,http://localhost:13806"
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("db error: %v", err)
	}
	defer pool.Close()

	store := NewStore(pool)
	if err := store.InitSchema(ctx); err != nil {
		log.Fatalf("schema error: %v", err)
	}

	srv := &Server{store: store, allowedOrigins: parseOrigins(cors)}
	httpSrv := &http.Server{
		Addr:              "127.0.0.1:" + port,
		Handler:           srv.routes(),
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("FeatureControl API listening on 127.0.0.1:%s", port)
	log.Fatal(httpSrv.ListenAndServe())
}
