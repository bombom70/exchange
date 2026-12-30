package handler

import (
	"errors"
	"exchange/internal/service"
	"fmt"
	"net/http"
	"strings"
)

var (
	ErrCurrencyCodeNotFound      = "Код валюты отсутствует в адресе"
	ErrCurrencyCodesPairNotFound = "Коды валют пары отсутствуют в адресе"
	ErrServer                    = "Ошибка сервера"
	ErrInvalidMethod             = "Invalid request method"
	ErrInvalidDataForm           = "Invalid form data"
	contentType                  = "application/json"
)

type Handler struct {
	service *service.CurrencyService
}

func NewHandler(service *service.CurrencyService) *Handler {
	return &Handler{service: service}
}

func handleServiceError(err error) (int, string) {
	if err != nil {
		if errors.Is(err, service.ErrValidationHasNumber) {
			return http.StatusBadRequest, err.Error()
		}

		if errors.Is(err, service.ErrValidationLowerCase) {
			return http.StatusBadRequest, err.Error()
		}

		if errors.Is(err, service.ErrValidationSpecialChars) {
			return http.StatusBadRequest, err.Error()
		}

		if errors.Is(err, service.ErrValidationMoreLongerCode) {
			return http.StatusBadRequest, err.Error()
		}

		if errors.Is(err, service.ErrMissingCurrencyField) {
			return http.StatusBadRequest, err.Error()
		}

		if errors.Is(err, service.ErrCurrencyAlreadyExists) {
			return http.StatusConflict, err.Error()
		}

		if errors.Is(err, service.ErrSameCurrencyCode) {
			return http.StatusBadRequest, err.Error()
		}

		if errors.Is(err, service.ErrExchangeRateNotFound) {
			return http.StatusNotFound, err.Error()
		}

		if errors.Is(err, service.ErrValidationLessLongerCode) {
			return http.StatusBadRequest, err.Error()
		}

		if errors.Is(err, service.ErrValidationMoreLongerCode) {
			return http.StatusBadRequest, err.Error()
		}

		if errors.Is(err, service.ErrInvalidRate) {
			return http.StatusBadRequest, err.Error()
		}

		if errors.Is(err, service.ErrCurrencyAlreadyExists) {
			return http.StatusNotFound, err.Error()
		}

		if errors.Is(err, service.ErrEmptyParameters) {
			return http.StatusBadRequest, err.Error()
		}

		if errors.Is(err, service.ErrInvalidAmount) {
			return http.StatusBadRequest, err.Error()
		}

		if errors.Is(err, service.ErrCurrencyPairNotFound) {
			return http.StatusNotFound, err.Error()
		}

		if errors.Is(err, service.ErrMissingCurrencyNotFound) {
			return http.StatusNotFound, err.Error()
		}

		if errors.Is(err, service.ErrValidationLessLongerCode) {
			return http.StatusBadRequest, err.Error()
		}

		return http.StatusInternalServerError, err.Error()
	}
	return 0, ""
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
	statusCode, errMsg := handleServiceError(err)

	fmt.Println(statusCode, errMsg)
	if errMsg != "" {
		responseWithError(w, statusCode, errMsg, contentType)
		return
	}

	responseWithJSON(w, http.StatusOK, currency, contentType)
}

func (h *Handler) PostCurrencies(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, ErrInvalidMethod, http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, ErrInvalidDataForm, http.StatusBadRequest)
		return
	}

	name := r.FormValue("name")
	code := r.FormValue("code")
	sign := r.FormValue("sign")

	ctx := r.Context()
	currency, err := h.service.CreateCurrency(ctx, name, code, sign)
	statusCode, errMsg := handleServiceError(err)

	if errMsg != "" {
		responseWithError(w, statusCode, errMsg, contentType)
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
	statusCode, errMsg := handleServiceError(err)

	if errMsg != "" {
		responseWithError(w, statusCode, errMsg, contentType)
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
	if len(codes) != 6 {
		responseWithError(w, http.StatusBadRequest, ErrCurrencyCodesPairNotFound, contentType)
		return
	}
	rate, err := h.service.GetExchangeRate(ctx, codes)
	statusCode, errMsg := handleServiceError(err)

	if errMsg != "" {
		responseWithError(w, statusCode, errMsg, contentType)
		return
	}

	responseWithJSON(w, http.StatusOK, rate, contentType)
}

func (h *Handler) PostExchangeRates(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, ErrInvalidMethod, http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, ErrInvalidDataForm, http.StatusBadRequest)
		return
	}

	baseCurrencyCode := r.FormValue("baseCurrencyCode")
	targetCurrencyCode := r.FormValue("targetCurrencyCode")
	rate := r.FormValue("rate")
	ctx := r.Context()
	excRates, err := h.service.CreateExChangeRates(ctx, baseCurrencyCode, targetCurrencyCode, rate)
	statusCode, errMsg := handleServiceError(err)

	if errMsg != "" {
		responseWithError(w, statusCode, errMsg, contentType)
		return
	}

	responseWithJSON(w, http.StatusCreated, excRates, contentType)
}

func (h *Handler) PatchExchangeRates(w http.ResponseWriter, r *http.Request) {
	if r.Method != "PATCH" {
		http.Error(w, ErrInvalidMethod, http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, ErrInvalidDataForm, http.StatusBadRequest)
		return
	}

	rate := r.FormValue("rate")
	codes := strings.TrimPrefix(r.URL.Path, "/exchangeRate/")
	if len(codes) != 6 {
		responseWithError(w, http.StatusBadRequest, ErrCurrencyCodesPairNotFound, contentType)
		return
	}
	ctx := r.Context()
	excRates, err := h.service.UpdateExChangeRates(ctx, codes, rate)
	statusCode, errMsg := handleServiceError(err)

	if errMsg != "" {
		responseWithError(w, statusCode, errMsg, contentType)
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
	amount := q.Get("amount")

	ctx := r.Context()
	res, err := h.service.Exchange(ctx, baseCurrency, targetCurrency, amount)
	statusCode, errMsg := handleServiceError(err)

	if errMsg != "" {
		responseWithError(w, statusCode, errMsg, contentType)
		return
	}

	responseWithJSON(w, http.StatusOK, res, contentType)
}
