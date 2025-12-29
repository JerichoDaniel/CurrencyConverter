package main

import (
	"CurrencyConverter/logic"
	"CurrencyConverter/request"
	"CurrencyConverter/types"
	"flag"
	"fmt"
	"log"
)

func main() {
	//Консольные флаги
	var fromCurrency string
	var toCurrency string
	var amount float64
	var showHelp bool
	var showList bool

	flag.StringVar(&fromCurrency, "from", "USD", "исходная валюта (например USD)")
	flag.StringVar(&toCurrency, "to", "RUB", "целевая валюта (например USD)")
	flag.Float64Var(&amount, "amount", 1.0, "сумма для конвертации")
	flag.BoolVar(&showHelp, "help", false, "показать справку")
	flag.BoolVar(&showList, "list", false, "список доступных валют")
	flag.Parse()

	if showHelp {
		types.PrintHelp()
		return
	}

	if showList {
		types.PrintCurrencyList()
		return
	}

	rates, err := request.GetJSON()
	if err != nil {
		log.Fatal("Ошибка получения курсов с сайта: ", err)
	}

	//Вывод
	fmt.Printf("Конвертируем: %.2f %s → %s\n", amount, fromCurrency, toCurrency)

	result, err := logic.ConvertCurrency(amount, fromCurrency, toCurrency, rates)
	if err != nil {
		log.Fatalf("Ошибка конвертации: %v, попробуйте ввести абревиатуру большими буквами.", err)
	}

	fmt.Printf("Результат: %.2f %s = %.2f %s\n", amount, fromCurrency, result, toCurrency)

}
