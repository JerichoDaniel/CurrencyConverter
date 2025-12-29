package types

import "fmt"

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

func PrintCurrencyList() {
	fmt.Println("NGN: Найр\nTHB: Батов\nMMK: Кьятов\nBYN: Белорусский рубль     \nBRL: Бразильский реал      \nHKD: Гонконгский доллар    \nQAR: Катарский риал        \nCUP: Кубинских песо        \nRON: Румынский лей\nTRY: Турецких лир\nAUD: Австралийский доллар  \nAZN: Азербайджанский манат \nBGN: Болгарский лев        \nAED: Дирхам ОАЭ\nIRR: Иранских риалов\nSAR: Саудовский риял\nSGD: Сингапурский доллар\nTJS: Сомони\nVND: Донгов\nEGP: Египетских фунтов\nIDR: Рупий\nNOK: Норвежских крон\nCHF: Швейцарский франк\nMNT: Тугриков\nTMT: Новый туркменский манат\nETB: Эфиопских быров\nZAR: Рэндов\nDZD: Алжирских динаров\nGEL: Лари\nUSD: Доллар США\nKGS: Сомов\nNZD: Новозеландский доллар\nOMR: Оманский риал\nPLN: Злотый\nXDR: СДР (специальные права заимствования)\nDKK: Датская крона\nEUR: Евро\nUAH: Гривен\nCZK: Чешских крон\nSEK: Шведских крон\nRSD: Сербских динаров\nKRW: Вон\nJPY: Иен\nBHD: Бахрейнский динар\nBOB: Боливиано\nCAD: Канадский доллар\nCNY: Юань\nMDL: Молдавских леев\nBDT: Так\nUZS: Узбекских сумов\nGBP: Фунт стерлингов\nAMD: Армянских драмов\nHUF: Форинтов\nINR: Индийских рупий\nKZT: Тенге\n")
}

func PrintHelp() {
	fmt.Println("Флаги:")
	fmt.Println("  --help    Показать справку")
	fmt.Println("  --list    Показать список доступных валют")
	fmt.Println("  --from    Исходная валюта")
	fmt.Println("  --to      Целевая валюта")
	fmt.Println("  --amount  Сумма для конвертации")
	fmt.Println()
	fmt.Println("Пример: ")
	fmt.Println("converter.exe --from USD --to RUB --amount 100")
	fmt.Println("Конвертируем: 1.00 USD → RUB")
	fmt.Println("Результат: 1.00 USD = 80.72 RUB")
	fmt.Println()
	fmt.Println("Курсы валют предоставляются Центральным Банком РФ")
}
