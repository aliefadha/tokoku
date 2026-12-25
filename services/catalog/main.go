package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

type Product struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Price     int    `json:"price"`
	CostPrice int    `json:"-"`
}

func main() {
	ctx := context.Background()

	if err := godotenv.Load(); err != nil {
		log.Println("could not load .env file:", err)
	}

	databaseURL := os.Getenv("DATABASE_URL")

	if databaseURL == "" {
		log.Fatal("DATABASE_URL is not set")
	}
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		log.Fatalf("invalid database config: %v", err)
	}
	defer pool.Close()

	if err = pool.Ping(ctx); err != nil {
		log.Fatalf("cannot connect to database: %v", err)
	}

	log.Println("connected to database")

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		log.Println("GET /api/health")
		if err := pool.Ping(r.Context()); err != nil {
			log.Println("health check: ping database:", err)
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if err := json.NewEncoder(w).Encode(map[string]string{"status": "ok"}); err != nil {
			log.Println("encode health:", err)
		}
	})

	mux.HandleFunc("GET /api/products", func(w http.ResponseWriter, r *http.Request) {
		products := []Product{
			{
				ID:        1,
				Name:      "T-Shirts",
				Price:     100,
				CostPrice: 75,
			},
			{
				ID:        2,
				Name:      "Bottle",
				Price:     250,
				CostPrice: 225,
			},
		}
		log.Println("GET /api/products")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if err := json.NewEncoder(w).Encode(products); err != nil {
			log.Println("encode products:", err)
		}
	})

	err = http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatal(err)
	}
}
