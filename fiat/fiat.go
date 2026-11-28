package fiat

import (
	"net/url"
	"strconv"
	"strings"

	"github.com/dvgamerr-app/go-bitkub/bitkub"
)

const (
	defaultPage  = 1
	defaultLimit = 25
	maxLimit     = 100
)

type pageInfo struct {
	Page  int `json:"page"`
	Limit int `json:"limit"`
}

type pageResponse[I any] struct {
	Code       bitkub.V4Code `json:"code"`
	Message    string        `json:"message"`
	Data       []I           `json:"data"`
	Pagination pageInfo      `json:"pagination"`
}

func pagePath(path string, page, limit int) string {
	if page <= 0 && limit <= 0 {
		return path
	}
	if page <= 0 {
		page = defaultPage
	}
	if limit <= 0 {
		limit = defaultLimit
	}
	query := url.Values{}
	query.Set("page", strconv.Itoa(page))
	query.Set("limit", strconv.Itoa(min(limit, maxLimit)))
	return path + "?" + query.Encode()
}

func fetchPage[I any](path string, page, limit int) ([]I, pageInfo, error) {
	var response pageResponse[I]
	if err := bitkub.FetchSecureV4("GET", pagePath(path, page, limit), nil, &response); err != nil {
		return nil, pageInfo{}, err
	}
	envelope := bitkub.ResponseAPIV4{Code: response.Code, Message: response.Message}
	if err := envelope.Err(); err != nil {
		return nil, pageInfo{}, err
	}
	return response.Data, response.Pagination, nil
}

func parseFloat(value string) float64 {
	parsed, _ := strconv.ParseFloat(strings.TrimSpace(value), 64)
	return parsed
}
