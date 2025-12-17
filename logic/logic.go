package logic

import (
	"fmt"
	"CurrencyConverter/types"
)



// Логика конвертации
func ConvertCurrency(amount float64, currencyFrom, currencyTo string, cbrResponse types.CBRresponse) (float64, error) {
	rateFrom, err := findRate(currencyFrom, cbrResponse)
	if err != nil {
		return 0, err
	}
	rateTo, err := findRate(currencyTo, cbrResponse)
	if err != nil {
		return 0, err
	}
	result := (amount * rateFrom) / rateTo

	return result, nil
}

// Поиск цены за еденицу валюты
func findRate(currency string, cbr types.CBRresponse) (float64, error) {
	if currency == "RUB" {
		return 1.0, nil
	}

	curr, ok := cbr.Valute[currency]
	if !ok {
		return 0, fmt.Errorf("валюта %s не найдена", currency)
	}

	return curr.Value / float64(curr.Nominal), nil
}
