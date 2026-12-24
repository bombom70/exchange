package main

import (
	"exchange/internal/handler"
	"exchange/internal/service"
	"exchange/internal/storage"
	"log"
	"net/http"
)

func main() {
	db, err := storage.NewDB("exchange.db")
	if err != nil {
		log.Fatalf("failed to init db: %v", err)
	}
	defer db.Close()
	c := storage.NewCurrencyStore(db)
	s := service.NewCurrencyService(c)
	handlers := handler.NewHandler(c, s)
	http.HandleFunc("GET /currencies", handlers.GetCurrencies)
	http.HandleFunc("GET /currency/", handlers.GetCurrency)
	http.HandleFunc("POST /currencies", handlers.PostCurrencies)
	http.HandleFunc("GET /exchangeRates", handlers.GetExchangeRates)
	http.HandleFunc("GET /exchangeRate/", handlers.GetExchangeRate)
	http.HandleFunc("POST /exchangeRates/", handlers.PostExchangeRates)
	http.HandleFunc("PATCH /exchangeRate/", handlers.PatchExchangeRates)
	http.HandleFunc("GET /exchange", handlers.GetExchange)
	http.ListenAndServe(":8080", nil)
}
