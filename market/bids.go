package market

import (
	"github.com/dvgamerr-app/go-bitkub/bitkub"
)

type BidOrder struct {
	OrderID   string `json:"order_id"`
	Price     string `json:"price"`
	Side      string `json:"side"`
	Size      string `json:"size"`
	Timestamp int64  `json:"timestamp"`
	Volume    string `json:"volume"`
}

type BidsResponse struct {
	bitkub.Error
	Result []BidOrder `json:"result"`
}

func GetBids(symbol string, limit int) ([]BidOrder, error) {
	var result BidsResponse

	if err := bitkub.FetchNonSecure("GET", marketPath("/api/v3/market/bids", symbol, limit, false), nil, &result); err != nil {
		return nil, err
	}

	return result.Result, nil
}
