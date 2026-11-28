package market

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/dvgamerr-app/go-bitkub/bitkub"
	"github.com/dvgamerr-app/go-bitkub/utils"
)

// OrderHistoryItem represents an order history item in order info
type OrderHistoryItem struct {
	Amount    float64 `json:"amount"`
	Credit    float64 `json:"credit"`
	Fee       float64 `json:"fee"`
	ID        string  `json:"id"`
	Rate      float64 `json:"rate"`
	Timestamp int64   `json:"timestamp"`
	TxnID     string  `json:"txn_id"`
}

// OrderInfo represents detailed information about an order
type OrderInfo struct {
	ID            string             `json:"id"`             // Order id
	First         string             `json:"first"`          // First order id
	Parent        string             `json:"parent"`         // Parent order id
	Last          string             `json:"last"`           // Last order id
	ClientID      string             `json:"client_id"`      // Your id for reference
	PostOnly      bool               `json:"post_only"`      // Post only flag
	Amount        float64            `json:"amount"`         // Order amount
	Rate          float64            `json:"rate"`           // Order rate
	Fee           float64            `json:"fee"`            // Order fee
	Credit        float64            `json:"credit"`         // Order fee credit used
	Filled        float64            `json:"filled"`         // Filled amount
	Total         float64            `json:"total"`          // Total amount
	Status        string             `json:"status"`         // Order status: filled, unfilled, cancelled
	PartialFilled bool               `json:"partial_filled"` // Partially filled flag
	Remaining     float64            `json:"remaining"`      // Remaining amount
	History       []OrderHistoryItem `json:"history"`        // Order history
}

// OrderInfoResponse represents the response from /api/v3/market/order-info endpoint
type OrderInfoResponse struct {
	bitkub.Error
	Result OrderInfo `json:"result"`
}

// GetOrderInfo gets information regarding the specified order
// GET /api/v3/market/order-info
// symbol: The symbol (e.g. btc_thb)
// id: Order id
// side: Order side: buy or sell
func GetOrderInfo(symbol, id, side string) (*OrderInfo, error) {
	var response bitkub.ResponseAPI

	url := fmt.Sprintf("/api/v3/market/order-info?sym=%s&id=%s&sd=%s", utils.UppercaseSymbol(symbol), id, side)

	if err := bitkub.FetchSecure("GET", url, nil, &response); err != nil {
		return nil, err
	}

	if err := response.CheckResponseError(); err != nil {
		return nil, err
	}

	return bitkub.DecodeResult[OrderInfo](response.Result)
}

func (o *OrderInfo) UnmarshalJSON(data []byte) error {
	type orderInfoAlias OrderInfo
	payload := struct {
		*orderInfoAlias
		Amount json.RawMessage `json:"amount"`
	}{orderInfoAlias: (*orderInfoAlias)(o)}

	if err := json.Unmarshal(data, &payload); err != nil {
		return err
	}

	amount := strings.Trim(string(payload.Amount), `"`)
	if amount == "" || amount == "null" {
		o.Amount = 0
		return nil
	}

	parsed, err := strconv.ParseFloat(amount, 64)
	if err != nil {
		return fmt.Errorf("decoding order amount %q: %w", amount, err)
	}
	o.Amount = parsed
	return nil
}
