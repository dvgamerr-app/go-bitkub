package market

import (
	"strings"
	"time"

	"github.com/dvgamerr-app/go-bitkub/bitkub"
)

type Trade [4]any

type TradesResponse struct {
	bitkub.Error
	Result []Trade `json:"result"`
}

const unixMillisThreshold = 1e12

func (t Trade) Time() time.Time {
	value, _ := t[0].(float64)
	if value >= unixMillisThreshold {
		return time.UnixMilli(int64(value))
	}
	return time.Unix(int64(value), 0)
}

func (t Trade) Rate() float64 {
	value, _ := t[1].(float64)
	return value
}

func (t Trade) Amount() float64 {
	value, _ := t[2].(float64)
	return value
}

func (t Trade) Side() string {
	value, _ := t[3].(string)
	return strings.ToLower(value)
}

func GetTrades(symbol string, limit int) ([]Trade, error) {
	var result TradesResponse

	if err := bitkub.FetchNonSecure("GET", marketPath("/api/v3/market/trades", symbol, limit, true), nil, &result); err != nil {
		return nil, err
	}

	return result.Result, nil
}
