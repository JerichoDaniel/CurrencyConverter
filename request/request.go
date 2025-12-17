package request

import (
	"encoding/json"
	"io"
	"net/http"

	"CurrencyConverter/types"
)

func GetJSON() (types.CBRresponse, error) {

	//JSON запрос и его парсинг
	response, err := http.Get("https://www.cbr-xml-daily.ru/daily_json.js")
	if err != nil {
		return types.CBRresponse{}, err
	}

	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return types.CBRresponse{}, err
	}

	var cbrResponse types.CBRresponse
	err = json.Unmarshal(body, &cbrResponse)
	if err != nil {
		return types.CBRresponse{}, err
	}

	return cbrResponse, nil
}
