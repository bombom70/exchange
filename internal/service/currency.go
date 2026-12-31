package service

import (
	"context"
	"errors"
	"exchange/internal/models"
	"exchange/internal/storage"
	"math"
	"strconv"
)

type CurrencyService struct {
	store *storage.CurrencyStore
}

var (
	ErrMissingCurrencyField    = errors.New("Отсутствует нужное поле формы")
	ErrMissingCurrencyNotFound = errors.New("Валюта не найдена")
	ErrCurrencyAlreadyExists   = errors.New("Валюта с таким кодом уже существует")
	ErrExchangeRateNotFound    = errors.New("Обменный курс для пары не найден")
	ErrSameCurrencyCode        = errors.New("Код основной валюты совпадает с кодом целевой")
	ErrInvalidRate             = errors.New("Rate не является положительным числом")
	ErrInvalidAmount           = errors.New("Amount не является положительным числом")
	ErrCurrencyPairNotFound    = errors.New("Валютная пара отсутствует в базе данных")
	ErrEmptyParameters         = errors.New("Один или несколько обязательных GET параметров отсутствуют в адресе")
)

func NewCurrencyService(store *storage.CurrencyStore) *CurrencyService {
	return &CurrencyService{store: store}
}

func (s *CurrencyService) GetCurrencies(ctx context.Context) ([]models.Currency, error) {
	currencies, err := s.store.GetCurrencies(ctx)

	if err != nil {
		return nil, err
	}

	return currencies, nil
}

func (s *CurrencyService) GetCurrency(ctx context.Context, code string) (*models.Currency, error) {
	err := currencyValid(code)
	if err != nil {
		return nil, err
	}

	currency, err := s.store.GetCurrency(ctx, code)

	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			return nil, ErrMissingCurrencyNotFound
		}
		return nil, err
	}

	return currency, nil
}

func (s *CurrencyService) CreateCurrency(ctx context.Context, name, code, sign string) (*models.Currency, error) {
	if len(name) == 0 || len(code) == 0 || len(sign) == 0 {
		return nil, ErrMissingCurrencyField
	}

	err := currencyValid(code)
	if err != nil {
		return nil, err
	}

	currency, err := s.store.CreateCurrency(ctx, name, code, sign)
	if err != nil {
		if currency == nil {
			return nil, ErrCurrencyAlreadyExists
		}
		return nil, err
	}
	return currency, nil
}

func (s *CurrencyService) GetExchangeRates(ctx context.Context) ([]models.ExchangeRate, error) {
	rates, err := s.store.GetExchangeRates(ctx)

	return rates, err
}

func (s *CurrencyService) GetExchangeRate(ctx context.Context, codes string) (*models.ExchangeRate, error) {
	base, target := getCodes(codes)
	err := currencyValid(base)
	if err != nil {
		return nil, err
	}

	err = currencyValid(target)
	if err != nil {
		return nil, err
	}

	if base == target {
		return nil, ErrSameCurrencyCode
	}

	rate, err := s.store.GetExchangeRate(ctx, base, target)

	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			return nil, ErrExchangeRateNotFound
		}
		return nil, err
	}

	return rate, err
}

func (s *CurrencyService) CreateExChangeRates(ctx context.Context, baseCode, targetCode string, rateData string) (*models.ExchangeRate, error) {
	if len(baseCode) == 0 || len(targetCode) == 0 || len(rateData) == 0 {
		return nil, ErrMissingCurrencyField
	}

	err := currencyValid(baseCode)
	if err != nil {
		return nil, err
	}

	err = currencyValid(targetCode)
	if err != nil {
		return nil, err
	}

	rate, err := strconv.ParseFloat(rateData, 64)

	if baseCode == targetCode {
		return nil, ErrSameCurrencyCode
	}

	if err != nil || rate <= 0 {
		return nil, ErrInvalidRate
	}

	exRate, err := s.store.CreateExChangeRates(ctx, baseCode, targetCode, rate)
	if err != nil {
		if errors.Is(err, storage.ErrPairIsExists) {
			return nil, ErrCurrencyAlreadyExists
		}
		if errors.Is(err, storage.ErrCurrencyDoesNotExists) {
			return nil, ErrCurrencyPairNotFound
		}
		return nil, err
	}

	return exRate, err
}

func (s *CurrencyService) UpdateExChangeRates(ctx context.Context, codes, rateData string) (*models.ExchangeRate, error) {
	if rateData == "" {
		return nil, ErrMissingCurrencyField
	}

	rate, err := strconv.ParseFloat(rateData, 64)
	if err != nil || rate <= 0 {
		return nil, ErrInvalidRate
	}

	baseCode, targetCode := getCodes(codes)

	err = currencyValid(baseCode)
	if err != nil {
		return nil, err
	}

	err = currencyValid(targetCode)
	if err != nil {
		return nil, err
	}

	if baseCode == targetCode {
		return nil, ErrSameCurrencyCode
	}

	excRates, err := s.store.UpdateExChangeRates(ctx, baseCode, targetCode, rate)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			return nil, ErrCurrencyPairNotFound
		}
		return nil, err

	}
	return excRates, err
}

func (s *CurrencyService) Exchange(ctx context.Context, baseCode, targetCode, amountStr string) (*models.Exchange, error) {
	if len(baseCode) == 0 || len(targetCode) == 0 || len(amountStr) == 0 {
		return nil, ErrEmptyParameters
	}
	amount, err := strconv.ParseFloat(amountStr, 64)

	if err != nil || amount < 0 {
		return nil, ErrInvalidAmount
	}

	err = currencyValid(baseCode)
	if err != nil {
		return nil, err
	}

	err = currencyValid(targetCode)
	if err != nil {
		return nil, err
	}

	if baseCode == targetCode {
		return nil, ErrSameCurrencyCode
	}

	rate, err := s.store.Exchange(ctx, baseCode, targetCode)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			return nil, ErrCurrencyPairNotFound
		}
		return nil, err
	}

	baseCurrency, err := s.store.GetCurrency(ctx, baseCode)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			return nil, ErrCurrencyPairNotFound
		}
		return nil, err
	}

	targetCurrency, err := s.store.GetCurrency(ctx, targetCode)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			return nil, ErrCurrencyPairNotFound
		}
		return nil, err

	}

	convertedAmount := math.Round(amount*rate*100) / 100

	res := models.Exchange{
		BaseCurrency:    baseCurrency,
		TargetCurrency:  targetCurrency,
		Rate:            rate,
		Amount:          amount,
		ConvertedAmount: convertedAmount,
	}

	return &res, err
}
