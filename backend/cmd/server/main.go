package main

import (
	"cow-count-light/internal/handlers"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	router := mux.NewRouter()

	// API routes
	router.HandleFunc("/api/count", handlers.GetCount).Methods("GET")
	router.HandleFunc("/api/count/increase", handlers.IncreaseCount).Methods("POST")
	router.HandleFunc("/api/count/decrease", handlers.DecreaseCount).Methods("POST")
	router.HandleFunc("/api/count/increase-bulk", handlers.IncreaseBulk).Methods("POST")
	router.HandleFunc("/api/count/decrease-bulk", handlers.DecreaseBulk).Methods("POST")

	// CORS middleware
	router.Use(corsMiddleware)

	log.Println("Server starting on 0.0.0.0:8081")
	log.Fatal(http.ListenAndServe("0.0.0.0:8081", router))
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
