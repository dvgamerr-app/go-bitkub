package market

import (
	"fmt"

	"github.com/dvgamerr-app/go-bitkub/bitkub"
)

type DepthEntry [2]float64

type DepthResult struct {
	Asks []DepthEntry `json:"asks"`
	Bids []DepthEntry `json:"bids"`
}

type DepthResponse struct {
	bitkub.Error
	Result DepthResult `json:"result"`
}

func GetDepth(symbol string, limit int) (*DepthResult, error) {
	var response DepthResponse

	if err := bitkub.FetchNonSecure("GET", marketPath("/api/v3/market/depth", symbol, limit, true), nil, &response); err != nil {
		return nil, err
	}

	result := response.Result
	if len(result.Asks) == 0 && len(result.Bids) == 0 {
		return nil, fmt.Errorf("invalid symbol or no data available for %s", symbol)
	}

	return &result, nil
}
