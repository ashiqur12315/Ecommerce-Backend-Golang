package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"sync"
)

type Product struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Price int    `json:"price"`
}

var (
	mu       sync.RWMutex
	products = []Product{{ID: 1, Name: "Laptop", Price: 1000}, {ID: 2, Name: "Smartphone", Price: 500}}
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /products", func(w http.ResponseWriter, r *http.Request) {
		mu.RLock()
		defer mu.RUnlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(products)
	})

	mux.HandleFunc("GET /products/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, "Inavlid product id", http.StatusBadRequest)
			return
		}
		mu.RLock()
		defer mu.RUnlock()
		for _, p := range products {
			if p.ID == id {
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(p)
				return
			}
			http.Error(w, "product not found", http.StatusNotFound)
		}
	})
}
