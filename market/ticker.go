package market

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/dvgamerr-app/go-bitkub/bitkub"
	"github.com/dvgamerr-app/go-bitkub/utils"
)

type Ticker struct {
	Symbol        string  `json:"symbol"`
	ID            int     `json:"id"`
	Last          float64 `json:"last"`
	LowestAsk     float64 `json:"lowestAsk"`
	HighestBid    float64 `json:"highestBid"`
	PercentChange float64 `json:"percentChange"`
	BaseVolume    float64 `json:"baseVolume"`
	QuoteVolume   float64 `json:"quoteVolume"`
	IsFrozen      int     `json:"isFrozen"`
	High24hr      float64 `json:"high24hr"`
	Low24hr       float64 `json:"low24hr"`
	Change        float64 `json:"change"`
	PrevClose     float64 `json:"prevClose"`
	PrevOpen      float64 `json:"prevOpen"`
}

type tickerV3 struct {
	Symbol        string `json:"symbol"`
	Last          string `json:"last"`
	LowestAsk     string `json:"lowest_ask"`
	HighestBid    string `json:"highest_bid"`
	PercentChange string `json:"percent_change"`
	BaseVolume    string `json:"base_volume"`
	QuoteVolume   string `json:"quote_volume"`
	High24hr      string `json:"high_24_hr"`
	Low24hr       string `json:"low_24_hr"`
}

func GetTicker(symbol string) ([]Ticker, error) {
	path := "/api/v3/market/ticker"
	if symbol != "" {
		path += "?sym=" + url.QueryEscape(utils.BaseQuoteSymbol(symbol))
	}

	var raw json.RawMessage
	if err := bitkub.FetchNonSecure("GET", path, nil, &raw); err != nil {
		return nil, err
	}

	if trimmed := bytes.TrimSpace(raw); len(trimmed) > 0 && trimmed[0] == '{' {
		var failure bitkub.Error
		if err := json.Unmarshal(trimmed, &failure); err != nil {
			return nil, fmt.Errorf("decoding response: %w", err)
		}
		return nil, fmt.Errorf("invalid symbol or no data available for %s: [error %d] %s", symbol, failure.Error, bitkub.ErrorCode[failure.Error])
	}

	var items []tickerV3
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	result := make([]Ticker, 0, len(items))
	for _, item := range items {
		result = append(result, Ticker{
			Symbol:        item.Symbol,
			Last:          parseFloat(item.Last),
			LowestAsk:     parseFloat(item.LowestAsk),
			HighestBid:    parseFloat(item.HighestBid),
			PercentChange: parseFloat(item.PercentChange),
			BaseVolume:    parseFloat(item.BaseVolume),
			QuoteVolume:   parseFloat(item.QuoteVolume),
			High24hr:      parseFloat(item.High24hr),
			Low24hr:       parseFloat(item.Low24hr),
		})
	}

	if symbol != "" && len(result) == 0 {
		return nil, fmt.Errorf("invalid symbol or no data available for %s", symbol)
	}

	return result, nil
}
