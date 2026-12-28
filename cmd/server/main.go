package main

import (
	"exchange/internal/handler"
	"exchange/internal/service"
	"exchange/internal/storage"
	"log"
	"net/http"
)

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Явно перечислите origin'ы фронтенда. Не используйте "*", если нужен Authorization/cookies.
		w.Header().Set("Access-Control-Allow-Origin", "http://201.8.88.171:8080/")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Max-Age", "86400")

		// Preflight-запрос
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	db, err := storage.NewDB("exchange.db")
	if err != nil {
		log.Fatalf("failed to init db: %v", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("failed to close db: %v", err)
		}
	}()

	c := storage.NewCurrencyStore(db)
	s := service.NewCurrencyService(c)
	handlers := handler.NewHandler(c, s)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /currencies", handlers.GetCurrencies)
	mux.HandleFunc("GET /currency/", handlers.GetCurrency)
	mux.HandleFunc("POST /currencies", handlers.PostCurrencies)
	mux.HandleFunc("GET /exchangeRates", handlers.GetExchangeRates)
	mux.HandleFunc("GET /exchangeRate/", handlers.GetExchangeRate)
	mux.HandleFunc("POST /exchangeRates/", handlers.PostExchangeRates)
	mux.HandleFunc("PATCH /exchangeRate/", handlers.PatchExchangeRates)
	mux.HandleFunc("GET /exchange", handlers.GetExchange)

	handlerWithCORS := corsMiddleware(mux)

	if err := http.ListenAndServe(":8080", handlerWithCORS); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
