package models

type Currency struct {
	Id   int64  `json:"id"`
	Name string `json:"name"`
	Code string `json:"code"`
	Sign string `json:"sign"`
}

type ExchangeRate struct {
	Id             int64     `json:"id"`
	BaseCurrency   *Currency `json:"baseCurrency"`
	TargetCurrency *Currency `json:"targetCurrency"`
	Rate           float64   `json:"rate"`
}

type Exchange struct {
	BaseCurrency    *Currency `json:"baseCurrency"`
	TargetCurrency  *Currency `json:"targetCurrency"`
	Rate            float64   `json:"rate"`
	Amount          float64   `json:"amount"`
	ConvertedAmount float64   `json:"convertedAmount"`
}
