package request

import "testing"

func TestGetJSON(t *testing.T) {
	rates, err := GetJSON()
	if err != nil {
		t.Fatalf("Ошибка при запросе курсов: %v", err)
	}

	if rates.Valute == nil {
		t.Error("Valute map не инициализирована")
	}

	requiredCurrencies := []string{"USD", "EUR", "JPY"}
	for _, curr := range requiredCurrencies {
		_, ok := rates.Valute[curr]
		if !ok {
			t.Errorf("Валюта %s отсутствует в ответе", curr)
		}
	}
}
