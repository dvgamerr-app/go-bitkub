package market

import (
	"fmt"
	"net/url"

	"github.com/dvgamerr-app/go-bitkub/bitkub"
	"github.com/dvgamerr-app/go-bitkub/utils"
)

type OpenOrder struct {
	ID        string `json:"id"`
	Side      string `json:"side"`
	Type      string `json:"type"`
	Rate      string `json:"rate"`
	Fee       string `json:"fee"`
	Credit    string `json:"credit"`
	Amount    string `json:"amount"`
	Receive   string `json:"receive"`
	ParentID  string `json:"parent_id"`
	SuperID   string `json:"super_id"`
	ClientID  string `json:"client_id"`
	Timestamp int64  `json:"ts"`
}

type OrderHistory struct {
	TxnID         string `json:"txn_id"`
	OrderID       string `json:"order_id"`
	ParentOrderID string `json:"parent_order_id"`
	SuperOrderID  string `json:"super_order_id"`
	ClientID      string `json:"client_id"`
	TakenByMe     bool   `json:"taken_by_me"`
	IsMaker       bool   `json:"is_maker"`
	Side          string `json:"side"`
	Type          string `json:"type"`
	Rate          string `json:"rate"`
	Fee           string `json:"fee"`
	Credit        string `json:"credit"`
	Amount        string `json:"amount"`
	Timestamp     int64  `json:"ts"`
	OrderClosedAt int64  `json:"order_closed_at"`
}

type Pagination struct {
	Page    int    `json:"page,omitempty"`
	Last    int    `json:"last,omitempty"`
	Next    *int   `json:"next,omitempty"`
	Prev    *int   `json:"prev,omitempty"`
	Cursor  string `json:"cursor,omitempty"`
	HasNext bool   `json:"has_next,omitempty"`
}

type OrderHistoryParams struct {
	Symbol         string
	Page           string
	Limit          string
	Cursor         string
	Start          string
	End            string
	PaginationType string
}

type OrderHistoryResponse struct {
	bitkub.Error
	Result     []OrderHistory `json:"result"`
	Pagination Pagination     `json:"pagination"`
}

func GetOpenOrders(symbol string) ([]OpenOrder, error) {
	var response bitkub.ResponseAPI

	url := fmt.Sprintf("/api/v3/market/my-open-orders?sym=%s", utils.UppercaseSymbol(symbol))

	if err := bitkub.FetchSecure("GET", url, nil, &response); err != nil {
		return nil, err
	}

	if err := response.CheckResponseError(); err != nil {
		return nil, err
	}

	result, err := bitkub.DecodeResult[[]OpenOrder](response.Result)
	if err != nil {
		return nil, err
	}

	return *result, nil
}

func GetOrderHistory(params OrderHistoryParams) (*OrderHistoryResponse, error) {
	if params.Page != "" && params.Cursor != "" {
		return nil, fmt.Errorf("page and cursor cannot be used together")
	}

	query := url.Values{}
	query.Set("sym", utils.UppercaseSymbol(params.Symbol))
	for key, value := range map[string]string{
		"p":               params.Page,
		"lmt":             params.Limit,
		"cursor":          params.Cursor,
		"start":           params.Start,
		"end":             params.End,
		"pagination_type": params.PaginationType,
	} {
		if value != "" {
			query.Set(key, value)
		}
	}
	if params.Cursor != "" && params.PaginationType == "" {
		query.Set("pagination_type", "keyset")
	}

	var response OrderHistoryResponse
	if err := bitkub.FetchSecure("GET", "/api/v3/market/my-order-history?"+query.Encode(), nil, &response); err != nil {
		return nil, err
	}

	if err := (&bitkub.ResponseAPI{Error: response.GetError()}).CheckResponseError(); err != nil {
		return nil, err
	}

	return &response, nil
}
