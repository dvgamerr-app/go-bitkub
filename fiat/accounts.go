package fiat

import (
	"github.com/dvgamerr-app/go-bitkub/bitkub"
)

type BankAccount struct {
	ID   string `json:"id"`
	Bank string `json:"bank"`
	Name string `json:"name"`
	Time int64  `json:"time"`
}

type AccountsPagination struct {
	Page  int `json:"page"`
	Last  int `json:"last"`
	Limit int `json:"limit"`
}

type AccountsResponse struct {
	bitkub.Error
	Result     []BankAccount      `json:"result"`
	Pagination AccountsPagination `json:"pagination"`
}

type AccountsParams struct {
	Page  int
	Limit int
}

func GetAccounts(params AccountsParams) (*AccountsResponse, error) {
	items, page, err := fetchPage[BankAccount]("/api/v4/fiat/accounts", params.Page, params.Limit)
	if err != nil {
		return nil, err
	}

	return &AccountsResponse{
		Result:     items,
		Pagination: AccountsPagination{Page: page.Page, Limit: page.Limit},
	}, nil
}
