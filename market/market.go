package market

import (
	"net/url"
	"strconv"

	"github.com/dvgamerr-app/go-bitkub/bitkub"
	"github.com/dvgamerr-app/go-bitkub/utils"
)

func placeOrder[T any](path string, req any) (*T, error) {
	var response bitkub.ResponseAPI
	if err := bitkub.FetchSecure("POST", path, req, &response); err != nil {
		return nil, err
	}

	return bitkub.DecodeResult[T](response.Result)
}

const defaultMarketLimit = 10

func marketPath(endpoint string, symbol string, limit int, requireLimit bool) string {
	query := url.Values{}
	query.Set("sym", utils.BaseQuoteSymbol(symbol))
	if limit <= 0 && requireLimit {
		limit = defaultMarketLimit
	}
	if limit > 0 {
		query.Set("lmt", strconv.Itoa(limit))
	}
	return endpoint + "?" + query.Encode()
}
