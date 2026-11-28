package market

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/dvgamerr-app/go-bitkub/bitkub"
)

type routeFunc func(*http.Request) string

func (fn routeFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	body := "2000000000000"
	if req.URL.Path != "/api/v3/servertime" {
		body = fn(req)
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
}

func useRoute(t *testing.T, fn routeFunc) {
	t.Helper()
	if err := bitkub.Initlizer("api-key", "secret-key"); err != nil {
		t.Fatal(err)
	}
	bitkub.SetTransport(fn)
	t.Cleanup(func() { bitkub.SetTransport(nil) })
}

func TestGetTickerUsesV3(t *testing.T) {
	useRoute(t, func(req *http.Request) string {
		if req.URL.Path != "/api/v3/market/ticker" || req.URL.Query().Get("sym") != "BTC_THB" {
			t.Fatalf("unexpected request %s", req.URL)
		}
		return `[{"symbol":"BTC_THB","base_volume":"57.6","high_24_hr":"2108884.53","highest_bid":"2033465.38","last":"2033465.39","low_24_hr":"2000000","lowest_ask":"2033502.43","percent_change":"-3.12","quote_volume":"118012611.27"}]`
	})

	for _, symbol := range []string{"btc_thb", "THB_BTC"} {
		tickers, err := GetTicker(symbol)
		if err != nil {
			t.Fatal(err)
		}
		if len(tickers) != 1 || tickers[0].Symbol != "BTC_THB" || tickers[0].Last != 2033465.39 || tickers[0].PercentChange != -3.12 || tickers[0].LowestAsk != 2033502.43 {
			t.Fatalf("unexpected ticker %+v", tickers)
		}
	}
}

func TestGetTickerReportsObjectError(t *testing.T) {
	useRoute(t, func(*http.Request) string { return `{"error":11}` })

	if _, err := GetTicker("xxx_thb"); err == nil || !strings.Contains(err.Error(), "Invalid symbol") {
		t.Fatalf("unexpected error %v", err)
	}
}

func TestDepthAndTradesAlwaysSendLimit(t *testing.T) {
	useRoute(t, func(req *http.Request) string {
		if req.URL.Query().Get("lmt") != "10" || req.URL.Query().Get("sym") != "KUB_THB" {
			t.Fatalf("unexpected request %s", req.URL)
		}
		if req.URL.Path == "/api/v3/market/depth" {
			return `{"error":0,"result":{"asks":[[1,2]],"bids":[[1,2]]}}`
		}
		return `{"error":0,"result":[[1795853260,2033465.38,0.01624046,"SELL"]]}`
	})

	if _, err := GetDepth("thb_kub", 0); err != nil {
		t.Fatal(err)
	}
	if _, err := GetTrades("kub_thb", 0); err != nil {
		t.Fatal(err)
	}
}

func TestTradeAccessorsHandleSecondsAndMillis(t *testing.T) {
	seconds := Trade{float64(1795853260), 2033465.38, 0.01624046, "SELL"}
	if !seconds.Time().Equal(time.Unix(1795853260, 0)) || seconds.Rate() != 2033465.38 || seconds.Amount() != 0.01624046 || seconds.Side() != "sell" {
		t.Fatalf("unexpected trade accessors %v %v %v %v", seconds.Time(), seconds.Rate(), seconds.Amount(), seconds.Side())
	}

	millis := Trade{float64(1734661894000), 1.0, 2.0, "BUY"}
	if !millis.Time().Equal(time.UnixMilli(1734661894000)) {
		t.Fatalf("millisecond timestamp decoded as %v", millis.Time())
	}
}

func TestWalletAndBalancesUseV4(t *testing.T) {
	useRoute(t, func(req *http.Request) string {
		if req.Method != http.MethodGet {
			t.Fatalf("unexpected method %s", req.Method)
		}
		switch req.URL.Path {
		case "/api/v4/wallet/assets":
			return `{"code":"0","message":"success","data":{"BTC":"1000","eth":"100.5"}}`
		case "/api/v4/wallet/balances":
			return `{"code":"0","message":"success","data":[{"currency":"BTC","available":"1000","reserved":"100","total":"1100"}]}`
		}
		t.Fatalf("unexpected path %s", req.URL.Path)
		return ""
	})

	wallet, err := GetWallet()
	if err != nil || (*wallet)["BTC"] != 1000 || (*wallet)["ETH"] != 100.5 {
		t.Fatalf("wallet: %v %v", wallet, err)
	}
	balances, err := GetBalances()
	if err != nil || balances["BTC"] != (Balance{Available: 1000, Reserved: 100, Total: 1100}) {
		t.Fatalf("balances: %v %v", balances, err)
	}
}

func TestOrderHistoryEscapesCursor(t *testing.T) {
	useRoute(t, func(req *http.Request) string {
		query := req.URL.Query()
		if query.Get("cursor") != "ab+c/d==" || query.Get("pagination_type") != "keyset" || query.Get("sym") != "BTC_THB" {
			t.Fatalf("unexpected query %s", req.URL.RawQuery)
		}
		return `{"error":0,"result":[],"pagination":{"cursor":"e30=","has_next":false}}`
	})

	res, err := GetOrderHistory(OrderHistoryParams{Symbol: "btc_thb", Cursor: "ab+c/d=="})
	if err != nil || res.Pagination.Cursor != "e30=" {
		t.Fatalf("unexpected result %+v %v", res, err)
	}

	if _, err := GetOrderHistory(OrderHistoryParams{Symbol: "btc_thb", Page: "1", Cursor: "e30="}); err == nil {
		t.Fatalf("expected page and cursor conflict error")
	}
}

func TestOrderInfoAcceptsStringAmount(t *testing.T) {
	for _, amount := range []string{`"4000"`, `4000`} {
		useRoute(t, func(*http.Request) string {
			return `{"error":0,"result":{"id":"289","amount":` + amount + `,"rate":291000,"fee":10,"credit":10,"filled":3999.97,"total":4000,"status":"filled","partial_filled":false,"remaining":0,"history":[]}}`
		})

		info, err := GetOrderInfo("btc_thb", "289", "buy")
		if err != nil || info.Amount != 4000 || info.Rate != 291000 || info.Status != "filled" {
			t.Fatalf("unexpected order info for amount %s: %+v %v", amount, info, err)
		}
	}
}
