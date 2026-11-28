package market

import (
	"strconv"
	"strings"

	"github.com/dvgamerr-app/go-bitkub/bitkub"
)

type BitkubWallet map[string]float64

func GetWallet() (*BitkubWallet, error) {
	var response bitkub.ResponseAPIV4

	if err := bitkub.FetchSecureV4("GET", "/api/v4/wallet/assets", nil, &response); err != nil {
		return nil, err
	}

	assets, err := bitkub.DecodeResult[map[string]string](response.Data)
	if err != nil {
		return nil, err
	}

	wallet := make(BitkubWallet, len(*assets))
	for currency, amount := range *assets {
		wallet[strings.ToUpper(currency)] = parseFloat(amount)
	}

	return &wallet, nil
}

func parseFloat(value string) float64 {
	parsed, _ := strconv.ParseFloat(strings.TrimSpace(value), 64)
	return parsed
}
