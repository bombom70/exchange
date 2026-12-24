package handler

import (
	"errors"
	"exchange/internal/service"
	"exchange/internal/storage"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

var (
	ErrCurrencyCodeNotFound = "Код валюты отсутствует в адресе"
	ErrServer               = "Ошибка сервера"
	ErrInvalidMethod        = "Invalid request method"
	ErrEmptyParameters      = "Один или несколько обязательных GET параметров отсутствуют в адресе"
	ErrMissingFormField     = "Отсутствует нужное поле формы" // TODO: убрать, будет в сервисе
	contentType             = "application/json"
)

type Handler struct {
	store   *storage.CurrencyStore
	service *service.CurrencyService
}

func NewHandler(store *storage.CurrencyStore, service *service.CurrencyService) *Handler {
	return &Handler{store: store, service: service}
}

func (h *Handler) GetCurrencies(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, ErrInvalidMethod, http.StatusMethodNotAllowed)
		return
	}
	ctx := r.Context()
	currencies, err := h.service.GetCurrencies(ctx)

	if err != nil {
		responseWithError(w, http.StatusInternalServerError, ErrServer, contentType)
		return
	}

	responseWithJSON(w, http.StatusOK, currencies, contentType)
}

func (h *Handler) GetCurrency(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, ErrInvalidMethod, http.StatusMethodNotAllowed)
		return
	}
	code := strings.TrimPrefix(r.URL.Path, "/currency/")
	if strings.Trim(code, " ") == "" {
		responseWithError(w, http.StatusBadRequest, ErrCurrencyCodeNotFound, contentType)
		return
	}
	ctx := r.Context()
	currency, err := h.service.GetCurrency(ctx, code)

	if err != nil {
		if currency == nil {
			responseWithError(w, http.StatusNotFound, err.Error(), contentType)
			return
		}

		responseWithError(w, http.StatusInternalServerError, err.Error(), contentType)
		return
	}

	responseWithJSON(w, http.StatusOK, currency, contentType)
}

func (h *Handler) PostCurrencies(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, ErrInvalidMethod, http.StatusMethodNotAllowed)
		return
	}
	r.ParseForm()
	name := r.FormValue("name")
	code := r.FormValue("code")
	sign := r.FormValue("sign")

	ctx := r.Context()
	currency, err := h.service.CreateCurrency(ctx, name, code, sign)
	if err != nil {
		if errors.Is(err, service.ErrMissingCurrencyField) {
			responseWithError(w, http.StatusBadRequest, err.Error(), contentType)
			return
		}
		if errors.Is(err, service.ErrCurrencyAlreadyExists) {
			responseWithError(w, http.StatusConflict, err.Error(), contentType)
			return
		}
		responseWithError(w, http.StatusInternalServerError, err.Error(), contentType)
		return
	}

	responseWithJSON(w, http.StatusCreated, currency, contentType)
}

func (h *Handler) GetExchangeRates(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, ErrInvalidMethod, http.StatusMethodNotAllowed)
		return
	}
	ctx := r.Context()
	currencies, err := h.service.GetExchangeRates(ctx)

	if err != nil {
		fmt.Println(err)
		responseWithError(w, http.StatusInternalServerError, ErrServer, contentType)
		return
	}

	responseWithJSON(w, http.StatusOK, currencies, contentType)
}

func (h *Handler) GetExchangeRate(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, ErrInvalidMethod, http.StatusMethodNotAllowed)
		return
	}
	codes := strings.TrimPrefix(r.URL.Path, "/exchangeRate/")
	ctx := r.Context()
	rate, err := h.service.GetExchangeRate(ctx, codes)

	if err != nil {
		if errors.Is(err, service.ErrCurrencyCodesPairNotFound) {
			responseWithError(w, http.StatusBadRequest, err.Error(), contentType)
			return
		}
		if errors.Is(err, service.ErrExchangeRateNotFound) {
			responseWithError(w, http.StatusNotFound, err.Error(), contentType)
			return
		}
		responseWithError(w, http.StatusInternalServerError, ErrServer, contentType)
		return
	}

	responseWithJSON(w, http.StatusOK, rate, contentType)
}

func (h *Handler) PostExchangeRates(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, ErrInvalidMethod, http.StatusMethodNotAllowed)
		return
	}
	r.ParseForm()
	baseCurrencyCode := r.FormValue("baseCurrencyCode")
	targetCurrencyCode := r.FormValue("targetCurrencyCode")
	rate := r.FormValue("rate")
	ctx := r.Context()
	excRates, err := h.service.CreateExChangeRates(ctx, baseCurrencyCode, targetCurrencyCode, rate)

	if err != nil {
		if errors.Is(err, service.ErrMissingCurrencyField) {
			responseWithError(w, http.StatusBadRequest, ErrMissingFormField, contentType)
			return
		}
		if errors.Is(err, service.ErrSameCurrencyCode) {
			responseWithError(w, http.StatusBadRequest, err.Error(), contentType)
			return
		}

		if errors.Is(err, service.ErrInvalidRate) {
			responseWithError(w, http.StatusBadRequest, err.Error(), contentType)
			return
		}
		if errors.Is(err, storage.ErrPairIsExists) {
			responseWithError(w, http.StatusConflict, err.Error(), contentType)
			return
		}
		if errors.Is(err, storage.ErrCurrencyDoesNotExists) {
			responseWithError(w, http.StatusNotFound, err.Error(), contentType)
			return
		}
		responseWithError(w, http.StatusInternalServerError, err.Error(), contentType)
		return
	}
	responseWithJSON(w, http.StatusCreated, excRates, contentType)
}

func (h *Handler) PatchExchangeRates(w http.ResponseWriter, r *http.Request) {
	if r.Method != "PATCH" {
		http.Error(w, ErrInvalidMethod, http.StatusMethodNotAllowed)
		return
	}
	r.ParseForm()
	rate := r.FormValue("rate")
	codes := strings.TrimPrefix(r.URL.Path, "/exchangeRate/")
	ctx := r.Context()
	excRates, err := h.service.UpdateExChangeRates(ctx, codes, rate)

	if err != nil {
		if errros.Is(err, service.ErrCurrencyCodesPairNotFound)len(codes) != 6 {
			responseWithError(w, http.StatusBadRequest, err.Error(), contentType)
			return
		}
		if errors.Is(err, ErrSameCurrencyCode) {
			responseWithError(w, http.StatusBadRequest, ErrSameCurrencyCode, contentType)
			return
		}
		if errors.Is(err, ErrInvalidRate) {
			responseWithError(w, http.StatusBadRequest, ErrInvalidRate, contentType)
			return
		}
		if errors.Is(err, service.ErrCurrencyPairNotFound) {
			responseWithError(w, http.StatusNotFound, err.Error(), contentType)
			return
		}
		responseWithError(w, http.StatusInternalServerError, err.Error(), contentType)
		return
	}
	responseWithJSON(w, http.StatusOK, excRates, contentType)
}

func (h *Handler) GetExchange(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, ErrInvalidMethod, http.StatusMethodNotAllowed)
		return
	}
	q := r.URL.Query()
	baseCurrency := q.Get("from")
	targetCurrency := q.Get("to")
	amountStr := q.Get("amount")
	amount, err := strconv.Atoi(amountStr)

	if len(baseCurrency) == 0 || len(targetCurrency) == 0 || len(amountStr) == 0 {
		responseWithError(w, http.StatusBadRequest, ErrEmptyParameters, contentType)
		return
	}

	if err != nil || amount < 1 {
		responseWithError(w, http.StatusBadRequest, ErrInvalidRate, contentType)
		return
	}

	if baseCurrency == targetCurrency {
		responseWithError(w, http.StatusBadRequest, ErrSameCurrencyCode, contentType)
		return
	}

	ctx := r.Context()
	res, err := h.store.Exchange(ctx, baseCurrency, targetCurrency)
}
