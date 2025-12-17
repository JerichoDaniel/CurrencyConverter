# Currency Converter

Простая консольная утилита для конвертации валют на Go.

## 🚀 Возможности
- Конвертация между 35+ валютами
- Реальные курсы с сайта ЦБ РФ
- Простой CLI интерфейс
- Обработка ошибок и валидация

## Как использовать

Cкачиваем проэкт 

Откроем IDE и вводим:

## Переходим в папку с программой

```bash
cd C:\Users\user\GolandProjects\CurrencyConverter
```

Примечание: у вас может быть другой путь к программе

## Создаем .exe файл 

```bash
go build -o CurrencyConverter.exe
```

Примечание: приставка -o создаст файл в текущей папке 

## Откройте терминал (например PowerShell) и введите:

```bash
./CurrencyConverter.exe --from USD --to RUB --amount 100
```

Если все сделали правильно программа выведет: 

Конвертируем: 100.00 USD → RUB

Результат: 100.00 USD = 8038.07 RUB

## 🌍 Поддерживаемые валюты

CAD, QAR, MDL, NZD, PLN, SGD, DZD, GBP, BYN, DKK, IDR, RON, TRY, CZK, HUF, VND, MNT, NOK, OMR, SAR, THB, JPY
, AUD, KGS, CNY, TMT, UZS, UAH, SEK, AMD, BOB, BRL, HKD, EGP, IRR, CHF, ZAR, BHD, RSD, MMK, AZN, GEL, AED, I
NR, KZT, CUP, NGN, XDR, BGN, TJS, BDT, ETB, KRW, USD, EUR.

# Справка 

```bash
./CurrencyConverter.exe --help
```

# 🧪 Тесты 

## Запуск всех тестов 

```bash
go test ./...
```

## Запуск теста логики

```bash
go test ./logic
```

## Запуск теста запроса 

```bash
go test ./request
```

# 📡 Создано с использованием API ЦБ РФ

https://www.cbr-xml-daily.ru/daily_json.js

# Садовский Даниил Владимирович - Начинающий Go-разработчик

