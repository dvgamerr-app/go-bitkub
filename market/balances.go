package market

import (
	"strings"

	"github.com/dvgamerr-app/go-bitkub/bitkub"
)

type Balance struct {
	Available float64 `json:"available"`
	Reserved  float64 `json:"reserved"`
	Total     float64 `json:"total"`
}

type walletBalance struct {
	Currency  string `json:"currency"`
	Available string `json:"available"`
	Reserved  string `json:"reserved"`
	Total     string `json:"total"`
}

func GetBalances() (map[string]Balance, error) {
	var response bitkub.ResponseAPIV4

	if err := bitkub.FetchSecureV4("GET", "/api/v4/wallet/balances", nil, &response); err != nil {
		return nil, err
	}

	items, err := bitkub.DecodeResult[[]walletBalance](response.Data)
	if err != nil {
		return nil, err
	}

	balances := make(map[string]Balance, len(*items))
	for _, item := range *items {
		balances[strings.ToUpper(item.Currency)] = Balance{
			Available: parseFloat(item.Available),
			Reserved:  parseFloat(item.Reserved),
			Total:     parseFloat(item.Total),
		}
	}

	return balances, nil
}
