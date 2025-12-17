package types

type CBRresponse struct {
	Date         string       `json:"Date"`
	PreviousDate string       `json:"PreviousDate"`
	PreviousURL  string       `json:"PreviousURL"`
	Timestamp    string       `json:"Timestamp"`
	Valute       CurrencyMark `json:"Valute"` // Валюты внутри поля "Valute"
}

type CurrencyMark map[string]Currency

type Currency struct {
	ID       string  `json:"ID"`
	NumCode  string  `json:"NumCode"`
	CharCode string  `json:"CharCode"`
	Nominal  int     `json:"Nominal"`
	Name     string  `json:"Name"`
	Value    float64 `json:"Value"`
	Previous float64 `json:"Previous"`
}
