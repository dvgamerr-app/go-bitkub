package market

import (
	"github.com/dvgamerr-app/go-bitkub/bitkub"
)

type AskOrder struct {
	OrderID   string `json:"order_id"`
	Price     string `json:"price"`
	Side      string `json:"side"`
	Size      string `json:"size"`
	Timestamp int64  `json:"timestamp"`
	Volume    string `json:"volume"`
}

type AsksResponse struct {
	bitkub.Error
	Result []AskOrder `json:"result"`
}

func GetAsks(symbol string, limit int) ([]AskOrder, error) {
	var result AsksResponse

	if err := bitkub.FetchNonSecure("GET", marketPath("/api/v3/market/asks", symbol, limit, false), nil, &result); err != nil {
		return nil, err
	}

	return result.Result, nil
}
