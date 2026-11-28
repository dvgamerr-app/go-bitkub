package fiat

import (
	"fmt"

	"github.com/dvgamerr-app/go-bitkub/bitkub"
)

type WithdrawRequest struct {
	ID     string  `json:"id"`
	Amount float64 `json:"amt"`
}

type WithdrawResult struct {
	Transaction string  `json:"txn"`
	Account     string  `json:"acc"`
	Currency    string  `json:"cur"`
	Amount      float64 `json:"amt"`
	Fee         float64 `json:"fee"`
	Receive     float64 `json:"rec"`
	Timestamp   int64   `json:"ts"`
}

type WithdrawResponse struct {
	bitkub.Error
	Result WithdrawResult `json:"result"`
}

type withdrawRequestV4 struct {
	BankAccountNo string  `json:"bank_account_no"`
	Amount        float64 `json:"amount"`
}

type withdrawResultV4 struct {
	TxnID         string `json:"txn_id"`
	BankAccountNo string `json:"bank_account_no"`
	Currency      string `json:"currency"`
	Amount        string `json:"amount"`
	Fee           string `json:"fee"`
	Receive       string `json:"receive"`
	Time          int64  `json:"time"`
}

func Withdraw(req WithdrawRequest) (*WithdrawResult, error) {
	if req.ID == "" {
		return nil, fmt.Errorf("bank account number is required")
	}
	if req.Amount <= 0 {
		return nil, fmt.Errorf("amount must be greater than 0")
	}

	var response bitkub.ResponseAPIV4
	if err := bitkub.FetchSecureV4("POST", "/api/v4/fiat/withdraw", withdrawRequestV4{BankAccountNo: req.ID, Amount: req.Amount}, &response); err != nil {
		return nil, err
	}

	result, err := bitkub.DecodeResult[withdrawResultV4](response.Data)
	if err != nil {
		return nil, err
	}

	return &WithdrawResult{
		Transaction: result.TxnID,
		Account:     result.BankAccountNo,
		Currency:    result.Currency,
		Amount:      parseFloat(result.Amount),
		Fee:         parseFloat(result.Fee),
		Receive:     parseFloat(result.Receive),
		Timestamp:   result.Time,
	}, nil
}
