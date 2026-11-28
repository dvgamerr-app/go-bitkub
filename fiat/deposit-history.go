package fiat

import (
	"github.com/dvgamerr-app/go-bitkub/bitkub"
)

type DepositHistory struct {
	TxnID    string  `json:"txn_id"`
	Currency string  `json:"currency"`
	Amount   float64 `json:"amount"`
	Status   string  `json:"status"`
	Time     int64   `json:"time"`
}

type DepositHistoryPagination struct {
	Page  int `json:"page"`
	Last  int `json:"last"`
	Limit int `json:"limit"`
}

type DepositHistoryResponse struct {
	bitkub.Error
	Result     []DepositHistory         `json:"result"`
	Pagination DepositHistoryPagination `json:"pagination"`
}

type DepositHistoryParams struct {
	Page  int
	Limit int
}

type depositHistoryV4 struct {
	TxnID    string `json:"txn_id"`
	Currency string `json:"currency"`
	Amount   string `json:"amount"`
	Status   string `json:"status"`
	Time     int64  `json:"time"`
}

func GetDepositHistory(params DepositHistoryParams) (*DepositHistoryResponse, error) {
	items, page, err := fetchPage[depositHistoryV4]("/api/v4/fiat/deposit/history", params.Page, params.Limit)
	if err != nil {
		return nil, err
	}

	result := make([]DepositHistory, 0, len(items))
	for _, item := range items {
		result = append(result, DepositHistory{
			TxnID:    item.TxnID,
			Currency: item.Currency,
			Amount:   parseFloat(item.Amount),
			Status:   item.Status,
			Time:     item.Time,
		})
	}

	return &DepositHistoryResponse{
		Result:     result,
		Pagination: DepositHistoryPagination{Page: page.Page, Limit: page.Limit},
	}, nil
}
