package stream

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dvgamerr-app/go-bitkub/bitkub"
	"github.com/gorilla/websocket"
)

type serverTimeTransport struct{}

func (serverTimeTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("2000000000000")), Header: make(http.Header)}, nil
}

type fakePrivateServer struct {
	authCode  string
	auths     atomic.Int32
	pings     atomic.Int32
	userAgent atomic.Value
}

func (f *fakePrivateServer) handler(t *testing.T) http.HandlerFunc {
	upgrader := websocket.Upgrader{}
	return func(w http.ResponseWriter, r *http.Request) {
		f.userAgent.Store(r.Header.Get("User-Agent"))
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()

		for {
			var request map[string]any
			if err := conn.ReadJSON(&request); err != nil {
				return
			}
			switch request["event"] {
			case "auth":
				f.auths.Add(1)
				data, _ := request["data"].(map[string]any)
				if data["X-BTK-APIKEY"] != "api-key" || data["X-BTK-SIGN"] == "" || data["X-BTK-TIMESTAMP"] == "" {
					t.Errorf("auth payload missing fields: %v", data)
				}
				code := f.authCode
				if code == "" {
					code = "200"
				}
				conn.WriteJSON(map[string]any{"event": "auth", "code": code, "message": "Unauthorized", "data": map[string]any{}})
			case "subscribe":
				channel := request["channel"]
				conn.WriteJSON(map[string]any{"event": "subscribe", "channel": channel, "code": "200", "message": "Success", "data": map[string]any{"message": "Subscribed successfully"}})
				if channel == ChannelOrderUpdate {
					conn.WriteJSON(map[string]any{"event": "order_update", "code": "200", "message": "Success", "data": map[string]any{"order_id": "1", "symbol": "BTC_THB", "status": "partial_filled", "order_created_at": 1704067200000}})
				}
			case "ping":
				f.pings.Add(1)
				conn.WriteJSON(map[string]any{"event": "ping", "code": "200", "message": "Success", "data": map[string]any{"message": "pong"}})
			}
		}
	}
}

func startPrivate(t *testing.T, fake *fakePrivateServer, config PrivateConfig) (*PrivateStream, error) {
	t.Helper()
	if err := bitkub.Initlizer("api-key", "secret-key"); err != nil {
		t.Fatal(err)
	}
	bitkub.SetTransport(serverTimeTransport{})
	t.Cleanup(func() { bitkub.SetTransport(nil) })

	server := httptest.NewServer(fake.handler(t))
	t.Cleanup(server.Close)

	config.URL = "ws" + strings.TrimPrefix(server.URL, "http")
	s := NewPrivate(&config)
	t.Cleanup(func() { s.Close() })
	return s, s.Connect(context.Background(), ChannelOrderUpdate)
}

func waitFor(t *testing.T, s *PrivateStream, match func(Message) bool) Message {
	t.Helper()
	timeout := time.After(3 * time.Second)
	for {
		select {
		case msg := <-s.Messages():
			if match(msg) {
				return msg
			}
		case <-timeout:
			t.Fatalf("timed out waiting for message")
		}
	}
}

func TestPrivateStreamAuthenticatesAndDecodesOrderUpdate(t *testing.T) {
	fake := &fakePrivateServer{}
	s, err := startPrivate(t, fake, PrivateConfig{})
	if err != nil {
		t.Fatal(err)
	}

	msg := waitFor(t, s, func(m Message) bool { return m.Type == ChannelOrderUpdate })
	update, ok := msg.Data.(OrderUpdate)
	if !ok || msg.Error != nil || update.OrderID != "1" || update.Status.LegacyStatus() != "unfilled" {
		t.Fatalf("unexpected order update %+v %v", msg.Data, msg.Error)
	}
	if fake.userAgent.Load() != DefaultPrivateUserAgent {
		t.Fatalf("missing user agent: %v", fake.userAgent.Load())
	}
}

func TestPrivateStreamRejectsFailedAuth(t *testing.T) {
	_, err := startPrivate(t, &fakePrivateServer{authCode: "401"}, PrivateConfig{})
	if err == nil || !strings.Contains(err.Error(), "401") {
		t.Fatalf("expected auth failure, got %v", err)
	}
}

func TestPrivateStreamSendsJSONPing(t *testing.T) {
	fake := &fakePrivateServer{}
	s, err := startPrivate(t, fake, PrivateConfig{PingInterval: 50 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}

	waitFor(t, s, func(m Message) bool {
		data, _ := m.Data.(map[string]any)
		return m.Type == "ping" && data["message"] == "pong"
	})
	if fake.pings.Load() == 0 {
		t.Fatalf("server did not receive a ping event")
	}
}

func TestPrivateStreamRenewsSessionBeforeLifetime(t *testing.T) {
	fake := &fakePrivateServer{}
	s, err := startPrivate(t, fake, PrivateConfig{Lifetime: 200 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}

	waitFor(t, s, func(m Message) bool { return m.Type == "reconnected" })
	if fake.auths.Load() < 2 {
		t.Fatalf("session was not re-authenticated, auths=%d", fake.auths.Load())
	}
}

func TestOrderStatusLegacyMapping(t *testing.T) {
	cases := map[OrderStatus]string{
		OrderStatusNew:                   "unfilled",
		OrderStatusOpen:                  "unfilled",
		OrderStatusPartialFilled:         "unfilled",
		OrderStatusFilled:                "filled",
		OrderStatusCanceled:              "cancel",
		OrderStatusPartialFilledCanceled: "cancel",
		OrderStatusRejected:              "cancel",
		OrderStatusUntriggered:           "untriggered",
	}
	for status, want := range cases {
		if got := status.LegacyStatus(); got != want {
			t.Fatalf("%s.LegacyStatus() = %q, want %q", status, got, want)
		}
	}
}
