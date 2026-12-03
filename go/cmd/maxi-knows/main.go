package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"maxi-knows/internal/geo"
	"maxi-knows/internal/handlers"
	"maxi-knows/internal/monitoring"
)

func main() {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Verify the database connection before starting the server.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	err = db.PingContext(ctx)
	cancel()

	if err != nil {
		log.Fatalf("could not connect to database: %v", err)
	}

	handlers.RegisterRoutes(db, geo.NewService())

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           monitoring.Middleware(http.NewCrossOriginProtection().Handler(handlers.PasswordResetGate(db, http.DefaultServeMux))),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Println("Server running on http://localhost:8080")
	log.Fatal(srv.ListenAndServe())
}
