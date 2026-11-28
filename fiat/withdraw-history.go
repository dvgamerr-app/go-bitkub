package fiat

import (
	"github.com/dvgamerr-app/go-bitkub/bitkub"
)

type WithdrawHistory struct {
	TxnID    string  `json:"txn_id"`
	Currency string  `json:"currency"`
	Amount   string  `json:"amount"`
	Fee      float64 `json:"fee"`
	Status   string  `json:"status"`
	Time     int64   `json:"time"`
}

type WithdrawHistoryPagination struct {
	Page  int `json:"page"`
	Last  int `json:"last"`
	Limit int `json:"limit"`
}

type WithdrawHistoryResponse struct {
	bitkub.Error
	Result     []WithdrawHistory         `json:"result"`
	Pagination WithdrawHistoryPagination `json:"pagination"`
}

type WithdrawHistoryParams struct {
	Page  int
	Limit int
}

type withdrawHistoryV4 struct {
	TxnID    string `json:"txn_id"`
	Currency string `json:"currency"`
	Amount   string `json:"amount"`
	Fee      string `json:"fee"`
	Status   string `json:"status"`
	Time     int64  `json:"time"`
}

func GetWithdrawHistory(params WithdrawHistoryParams) (*WithdrawHistoryResponse, error) {
	items, page, err := fetchPage[withdrawHistoryV4]("/api/v4/fiat/withdraw/history", params.Page, params.Limit)
	if err != nil {
		return nil, err
	}

	result := make([]WithdrawHistory, 0, len(items))
	for _, item := range items {
		result = append(result, WithdrawHistory{
			TxnID:    item.TxnID,
			Currency: item.Currency,
			Amount:   item.Amount,
			Fee:      parseFloat(item.Fee),
			Status:   item.Status,
			Time:     item.Time,
		})
	}

	return &WithdrawHistoryResponse{
		Result:     result,
		Pagination: WithdrawHistoryPagination{Page: page.Page, Limit: page.Limit},
	}, nil
}
