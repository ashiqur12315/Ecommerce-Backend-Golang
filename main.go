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
			http.Error(w, "Invalid product id", http.StatusBadRequest)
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

	mux.HandleFunc("POST /products", func(w http.ResponseWriter, r *http.Request) {
		var newProduct Product
		if err := json.NewDecoder(r.Body).Decode(&newProduct); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		products = append(products, newProduct)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(newProduct)
	})

	mux.HandleFunc("PUT /products/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, "Invalid product id", http.StatusBadRequest)
			return
		}

		var updatedProduct Product
		if err := json.NewDecoder(r.Body).Decode(&updatedProduct); err != nil {
			http.Error(w, "Invalid Json", http.StatusBadRequest)
			return
		}

		mu.Lock()
		defer mu.Unlock()

		for i, p := range products {
			if p.ID == id {
				products[i] = updatedProduct
				w.Header().Set("Content-Type", "aaplication/json")
				json.NewEncoder(w).Encode(updatedProduct)
				return
			}
		}
		http.Error(w, "Product not found", http.StatusNotFound)
	})

	http.ListenAndServe(":8080", mux)
}
