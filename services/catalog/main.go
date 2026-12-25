package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type Product struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Price     int    `json:"price"`
	CostPrice int    `json:"-"`
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		log.Println("GET /api/health")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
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

	err := http.ListenAndServe(":8080", mux)

	if err != nil {
		log.Fatal(err)
	}
}
