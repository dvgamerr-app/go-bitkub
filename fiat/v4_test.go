package fiat

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/dvgamerr-app/go-bitkub/bitkub"
)

type routeFunc func(*http.Request) (int, string)

func (fn routeFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	status, body := 200, "2000000000000"
	if req.URL.Path != "/api/v3/servertime" {
		status, body = fn(req)
	}
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
}

func useRoute(t *testing.T, fn routeFunc) {
	t.Helper()
	if err := bitkub.Initlizer("api-key", "secret-key"); err != nil {
		t.Fatal(err)
	}
	bitkub.SetTransport(fn)
	t.Cleanup(func() { bitkub.SetTransport(nil) })
}

func TestGetAccountsUsesV4(t *testing.T) {
	useRoute(t, func(req *http.Request) (int, string) {
		if req.Method != http.MethodGet || req.URL.Path != "/api/v4/fiat/accounts" || req.URL.RawQuery != "limit=10&page=1" {
			t.Fatalf("unexpected request %s %s", req.Method, req.URL)
		}
		return 200, `{"code":0,"message":"success","data":[{"id":"123456","bank":"KBANK","name":"John Doe","time":1706745600}],"pagination":{"page":1,"limit":10}}`
	})

	res, err := GetAccounts(AccountsParams{Page: 1, Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Result) != 1 || res.Result[0].Bank != "KBANK" || res.Pagination.Page != 1 || res.Pagination.Limit != 10 {
		t.Fatalf("unexpected response %+v", res)
	}
}

func TestPagePathSendsPageAndLimitTogether(t *testing.T) {
	cases := map[[2]int]string{
		{0, 0}:   "/p",
		{2, 0}:   "/p?limit=25&page=2",
		{0, 50}:  "/p?limit=50&page=1",
		{1, 500}: "/p?limit=100&page=1",
	}
	for in, want := range cases {
		if got := pagePath("/p", in[0], in[1]); got != want {
			t.Fatalf("pagePath(%v) = %q, want %q", in, got, want)
		}
	}
}

func TestHistoryConvertsStringAmounts(t *testing.T) {
	useRoute(t, func(req *http.Request) (int, string) {
		switch req.URL.Path {
		case "/api/v4/fiat/deposit/history":
			return 200, `{"code":0,"message":"success","data":[{"txn_id":"THBDP1","currency":"THB","amount":"10000.50","status":"complete","time":1706745600}],"pagination":{"page":1,"limit":25}}`
		case "/api/v4/fiat/withdraw/history":
			return 200, `{"code":0,"message":"success","data":[{"txn_id":"THBWD1","currency":"THB","amount":"5000.00","fee":"10.00","status":"complete","time":1706745600}],"pagination":{"page":1,"limit":25}}`
		}
		t.Fatalf("unexpected path %s", req.URL.Path)
		return 0, ""
	})

	deposits, err := GetDepositHistory(DepositHistoryParams{})
	if err != nil || deposits.Result[0].Amount != 10000.50 {
		t.Fatalf("deposit history: %+v %v", deposits, err)
	}
	withdraws, err := GetWithdrawHistory(WithdrawHistoryParams{})
	if err != nil || withdraws.Result[0].Fee != 10 || withdraws.Result[0].Amount != "5000.00" {
		t.Fatalf("withdraw history: %+v %v", withdraws, err)
	}
}

func TestWithdrawSendsV4Body(t *testing.T) {
	useRoute(t, func(req *http.Request) (int, string) {
		if req.Method != http.MethodPost || req.URL.Path != "/api/v4/fiat/withdraw" {
			t.Fatalf("unexpected request %s %s", req.Method, req.URL)
		}
		var body map[string]any
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["bank_account_no"] != "1234567890" || body["amount"] != 5000.0 || len(body) != 2 {
			t.Fatalf("unexpected body %v", body)
		}
		return 200, `{"code":0,"message":"success","data":{"txn_id":"THBWD1","bank_account_no":"******7890","currency":"THB","amount":"5000.00","fee":"10.00","receive":"4990.00","time":1706745600}}`
	})

	res, err := Withdraw(WithdrawRequest{ID: "1234567890", Amount: 5000})
	if err != nil {
		t.Fatal(err)
	}
	if res.Transaction != "THBWD1" || res.Account != "******7890" || res.Receive != 4990 || res.Fee != 10 {
		t.Fatalf("unexpected result %+v", res)
	}
}

func TestFiatErrorCodeIsReported(t *testing.T) {
	useRoute(t, func(*http.Request) (int, string) {
		return 200, `{"code":5,"message":"invalid bank account","data":null}`
	})

	if _, err := GetAccounts(AccountsParams{}); err == nil || !strings.Contains(err.Error(), "invalid bank account") {
		t.Fatalf("unexpected error %v", err)
	}

	useRoute(t, func(*http.Request) (int, string) {
		return 403, `{"code":2,"message":"X-BTK-APIKEY header is required"}`
	})

	if _, err := GetAccounts(AccountsParams{}); err == nil || !strings.Contains(err.Error(), "HTTP 403") {
		t.Fatalf("unexpected error %v", err)
	}
}
