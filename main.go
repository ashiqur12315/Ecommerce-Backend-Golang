package main

import (
	"encoding/json"
	"net/http"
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
}
