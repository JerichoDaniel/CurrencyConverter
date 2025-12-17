package logic

import (
	"CurrencyConverter/types"
	"testing"
)

func TestConvert(t *testing.T) {

	testRates := types.CBRresponse{
		Valute: types.CurrencyMark{
			"USD": types.Currency{
				Nominal: 1,
				Value:   89.45,
			},
			"JPY": types.Currency{
				Nominal: 100,
				Value:   57.70,
			},
		},
	}

	rate, err := findRate("USD", testRates)
	if err != nil {
		t.Errorf("Ошибка для USD: %v", err)
	}
	if rate != 89.45 {
		t.Errorf("Неправильный курс для USD: ожидалось %.3f, получил %.3f", 89.45, rate)
	}

	rate, err = findRate("JPY", testRates)
	if err != nil {
		t.Errorf("Ошибка для JPY: %v", err)
	}
	expectedJPYRate := 57.70 / 100
	if !tolerance(rate, expectedJPYRate, 0.00001) {
		t.Errorf("Неправильный курс для JPY: ожидалось %.3f, получил %.3f", expectedJPYRate, rate)
	}

	rate, err = findRate("RUB", testRates)
	if err != nil {
		t.Errorf("Ошибка для RUB: %v", err)
	}
	if rate != 1.0 {
		t.Errorf("Неправильный курс для RUB: ожидалось %.3f, получил %.3f", 1.0, rate)
	}

	_, err = findRate("XFS", testRates)
	if err == nil {
		t.Error("Ожидалась ошибка но ее нет")
	}
}

func tolerance(a, b, tolerance float64) bool {
	diff := a - b
	if diff < 0 {
		diff = -diff
	}
	return diff <= tolerance
}

func TestConvertCurrency(t *testing.T) {
	testRates := types.CBRresponse{
		Valute: map[string]types.Currency{
			"USD": {Nominal: 1, Value: 89.45},
			"EUR": {Nominal: 1, Value: 96.78},
		},
	}

	result, err := ConvertCurrency(100, "USD", "EUR", testRates)
	if err != nil {
		t.Errorf("ConvertCurrency error: %v", err)
	}

	expected := (100 * 89.45) / 96.78
	if !tolerance(result, expected, 0.00001) {
		t.Errorf("ConvertCurrency: ожидалось %.2f, получил %.2f", expected, result)
	}
}
