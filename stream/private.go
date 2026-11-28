package stream

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/dvgamerr-app/go-bitkub/bitkub"
	"github.com/gorilla/websocket"
)

const (
	PrivateURL                = "wss://stream.bitkub.com/v3/private"
	DefaultPrivateUserAgent   = "go-bitkub-websocket-client/1.0.0"
	DefaultPrivatePingTime    = 4 * time.Minute
	DefaultPrivateLifetime    = 115 * time.Minute
	ChannelOrderUpdate        = "order_update"
	ChannelMatchUpdate        = "match_update"
	privateHandshakeTimeout   = 10 * time.Second
	privateSuccessCode        = "200"
	privateEventAuth          = "auth"
	privateEventSubscribe     = "subscribe"
	privateEventPing          = "ping"
	defaultPrivateReconnect   = 5 * time.Second
	defaultPrivateMessageSize = 100
)

type OrderStatus string

const (
	OrderStatusNew                   OrderStatus = "new"
	OrderStatusOpen                  OrderStatus = "open"
	OrderStatusPartialFilled         OrderStatus = "partial_filled"
	OrderStatusFilled                OrderStatus = "filled"
	OrderStatusCanceled              OrderStatus = "canceled"
	OrderStatusPartialFilledCanceled OrderStatus = "partial_filled_canceled"
	OrderStatusRejected              OrderStatus = "rejected"
	OrderStatusUntriggered           OrderStatus = "untriggered"
)

func (s OrderStatus) LegacyStatus() string {
	switch s {
	case OrderStatusNew, OrderStatusOpen, OrderStatusPartialFilled:
		return "unfilled"
	case OrderStatusFilled:
		return "filled"
	case OrderStatusCanceled, OrderStatusPartialFilledCanceled, OrderStatusRejected:
		return "cancel"
	default:
		return string(s)
	}
}

type OrderUpdate struct {
	UserID           string      `json:"user_id"`
	OrderID          string      `json:"order_id"`
	ClientID         *string     `json:"client_id"`
	Symbol           string      `json:"symbol"`
	Side             string      `json:"side"`
	Type             string      `json:"type"`
	Status           OrderStatus `json:"status"`
	Price            *string     `json:"price"`
	StopPrice        *string     `json:"stop_price"`
	OrderCurrency    string      `json:"order_currency"`
	OrderAmount      string      `json:"order_amount"`
	ExecutedCurrency string      `json:"executed_currency"`
	ExecutedAmount   string      `json:"executed_amount"`
	ReceivedCurrency string      `json:"received_currency"`
	ReceivedAmount   string      `json:"received_amount"`
	TotalFee         string      `json:"total_fee"`
	CreditUsed       string      `json:"credit_used"`
	NetFeePaid       string      `json:"net_fee_paid"`
	AvgFilledPrice   string      `json:"avg_filled_price"`
	PostOnly         bool        `json:"post_only"`
	CanceledBy       *string     `json:"canceled_by"`
	OrderCreatedAt   int64       `json:"order_created_at"`
	OrderTriggeredAt *int64      `json:"order_triggered_at"`
	OrderUpdatedAt   *int64      `json:"order_updated_at"`
}

type MatchUpdate struct {
	OrderID          string      `json:"order_id"`
	TxnID            string      `json:"txn_id"`
	ClientID         *string     `json:"client_id"`
	Symbol           string      `json:"symbol"`
	Type             string      `json:"type"`
	Status           OrderStatus `json:"status"`
	Side             string      `json:"side"`
	IsMaker          bool        `json:"is_maker"`
	Price            string      `json:"price"`
	ExecutedCurrency string      `json:"executed_currency"`
	ExecutedAmount   string      `json:"executed_amount"`
	ReceivedCurrency string      `json:"received_currency"`
	ReceivedAmount   string      `json:"received_amount"`
	FeeRate          string      `json:"fee_rate"`
	TotalFee         string      `json:"total_fee"`
	CreditUsed       string      `json:"credit_used"`
	NetFeePaid       string      `json:"net_fee_paid"`
	TxnTS            int64       `json:"txn_ts"`
}

type PrivateConfig struct {
	URL               string
	UserAgent         string
	PingInterval      time.Duration
	Lifetime          time.Duration
	ReconnectInterval time.Duration
	MaxReconnect      int
	MessageBuffer     int
}

type PrivateStream struct {
	config   PrivateConfig
	channels []string
	ctx      context.Context
	cancel   context.CancelFunc
	messages chan Message
	writeMu  sync.Mutex
	connMu   sync.Mutex
	conn     *websocket.Conn
	started  atomic.Bool
}

type privateEnvelope struct {
	Event   string          `json:"event"`
	Channel string          `json:"channel"`
	Code    string          `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func NewPrivate(config *PrivateConfig) *PrivateStream {
	cfg := PrivateConfig{}
	if config != nil {
		cfg = *config
	}
	if cfg.URL == "" {
		cfg.URL = PrivateURL
	}
	if cfg.UserAgent == "" {
		cfg.UserAgent = DefaultPrivateUserAgent
	}
	if cfg.PingInterval <= 0 {
		cfg.PingInterval = DefaultPrivatePingTime
	}
	if cfg.Lifetime <= 0 {
		cfg.Lifetime = DefaultPrivateLifetime
	}
	if cfg.ReconnectInterval <= 0 {
		cfg.ReconnectInterval = defaultPrivateReconnect
	}
	if cfg.MessageBuffer <= 0 {
		cfg.MessageBuffer = defaultPrivateMessageSize
	}

	ctx, cancel := context.WithCancel(context.Background())
	return &PrivateStream{
		config:   cfg,
		ctx:      ctx,
		cancel:   cancel,
		messages: make(chan Message, cfg.MessageBuffer),
	}
}

func (s *PrivateStream) Connect(ctx context.Context, channels ...string) error {
	if len(channels) == 0 {
		channels = []string{ChannelOrderUpdate, ChannelMatchUpdate}
	}
	if !s.started.CompareAndSwap(false, true) {
		return fmt.Errorf("already connected")
	}
	s.channels = channels

	conn, err := s.session(ctx)
	if err != nil {
		s.started.Store(false)
		return err
	}

	go s.run(conn)
	return nil
}

func (s *PrivateStream) Messages() <-chan Message {
	return s.messages
}

func (s *PrivateStream) Close() error {
	s.cancel()
	s.connMu.Lock()
	conn := s.conn
	s.connMu.Unlock()
	if conn != nil {
		s.writeMu.Lock()
		_ = conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""), time.Now().Add(time.Second))
		s.writeMu.Unlock()
		return conn.Close()
	}
	return nil
}

func (s *PrivateStream) session(ctx context.Context) (*websocket.Conn, error) {
	dialer := websocket.Dialer{HandshakeTimeout: privateHandshakeTimeout, Proxy: http.ProxyFromEnvironment}
	conn, _, err := dialer.DialContext(ctx, s.config.URL, http.Header{"User-Agent": {s.config.UserAgent}})
	if err != nil {
		return nil, fmt.Errorf("websocket dial failed: %w", err)
	}

	if err := s.handshake(ctx, conn); err != nil {
		conn.Close()
		return nil, err
	}

	s.connMu.Lock()
	s.conn = conn
	s.connMu.Unlock()
	return conn, nil
}

func (s *PrivateStream) handshake(ctx context.Context, conn *websocket.Conn) error {
	key, timestamp, signature, err := bitkub.SignWebSocketAuth(ctx)
	if err != nil {
		return err
	}

	auth := map[string]any{
		"event": privateEventAuth,
		"data": map[string]string{
			"X-BTK-APIKEY":    key,
			"X-BTK-SIGN":      signature,
			"X-BTK-TIMESTAMP": timestamp,
		},
	}
	if err := s.request(conn, auth, privateEventAuth, ""); err != nil {
		return err
	}

	for _, channel := range s.channels {
		subscribe := map[string]string{"event": privateEventSubscribe, "channel": channel}
		if err := s.request(conn, subscribe, privateEventSubscribe, channel); err != nil {
			return err
		}
	}
	return nil
}

func (s *PrivateStream) request(conn *websocket.Conn, payload any, event string, channel string) error {
	if err := s.write(conn, payload); err != nil {
		return fmt.Errorf("%s request: %w", event, err)
	}

	deadline := time.Now().Add(privateHandshakeTimeout)
	defer conn.SetReadDeadline(time.Time{})
	for {
		conn.SetReadDeadline(deadline)
		var envelope privateEnvelope
		if err := conn.ReadJSON(&envelope); err != nil {
			return fmt.Errorf("%s response: %w", event, err)
		}
		if envelope.Event != event || (channel != "" && envelope.Channel != channel) {
			continue
		}
		if envelope.Code != privateSuccessCode {
			return fmt.Errorf("%s %s failed: [%s] %s", event, channel, envelope.Code, envelope.Message)
		}
		return nil
	}
}

func (s *PrivateStream) write(conn *websocket.Conn, payload any) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	conn.SetWriteDeadline(time.Now().Add(privateHandshakeTimeout))
	return conn.WriteJSON(payload)
}

var errSessionExpired = errors.New("private websocket session lifetime reached")

func (s *PrivateStream) run(conn *websocket.Conn) {
	defer close(s.messages)

	for {
		err := s.serve(conn)
		if s.ctx.Err() != nil {
			return
		}
		if !errors.Is(err, errSessionExpired) {
			s.emit(Message{Error: err, Timestamp: time.Now()})
		}

		conn = s.reconnect(errors.Is(err, errSessionExpired))
		if conn == nil {
			return
		}
	}
}

func (s *PrivateStream) reconnect(immediate bool) *websocket.Conn {
	for attempt := 1; s.config.MaxReconnect <= 0 || attempt <= s.config.MaxReconnect; attempt++ {
		if !immediate || attempt > 1 {
			select {
			case <-s.ctx.Done():
				return nil
			case <-time.After(s.config.ReconnectInterval):
			}
		}

		conn, err := s.session(s.ctx)
		if err == nil {
			s.emit(Message{Type: "reconnected", Timestamp: time.Now()})
			return conn
		}
		if s.ctx.Err() != nil {
			return nil
		}
		s.emit(Message{Error: fmt.Errorf("reconnect failed (attempt %d): %w", attempt, err), Timestamp: time.Now()})
	}

	s.emit(Message{Error: fmt.Errorf("max reconnect attempts reached (%d)", s.config.MaxReconnect), Timestamp: time.Now()})
	return nil
}

func (s *PrivateStream) serve(conn *websocket.Conn) error {
	done := make(chan struct{})
	var expired atomic.Bool
	defer close(done)
	defer conn.Close()

	go func() {
		ping := time.NewTicker(s.config.PingInterval)
		lifetime := time.NewTimer(s.config.Lifetime)
		defer ping.Stop()
		defer lifetime.Stop()
		for {
			select {
			case <-done:
				return
			case <-s.ctx.Done():
				conn.Close()
				return
			case <-lifetime.C:
				expired.Store(true)
				conn.Close()
				return
			case <-ping.C:
				if err := s.write(conn, map[string]string{"event": privateEventPing}); err != nil {
					conn.Close()
					return
				}
			}
		}
	}()

	for {
		var envelope privateEnvelope
		if err := conn.ReadJSON(&envelope); err != nil {
			if expired.Load() {
				return errSessionExpired
			}
			return fmt.Errorf("private websocket read: %w", err)
		}
		s.emit(decodePrivate(envelope))
	}
}

func decodePrivate(envelope privateEnvelope) Message {
	message := Message{Type: envelope.Event, Timestamp: time.Now()}
	if envelope.Code != "" && envelope.Code != privateSuccessCode {
		message.Error = fmt.Errorf("%s %s: [%s] %s", envelope.Event, envelope.Channel, envelope.Code, envelope.Message)
		return message
	}

	var err error
	switch envelope.Event {
	case ChannelOrderUpdate:
		var data OrderUpdate
		err = json.Unmarshal(envelope.Data, &data)
		message.Data = data
	case ChannelMatchUpdate:
		var data MatchUpdate
		err = json.Unmarshal(envelope.Data, &data)
		message.Data = data
	default:
		var data map[string]any
		if len(envelope.Data) > 0 {
			err = json.Unmarshal(envelope.Data, &data)
		}
		message.Data = data
	}
	if err != nil {
		message.Error = fmt.Errorf("decode %s: %w", envelope.Event, err)
	}
	return message
}

func (s *PrivateStream) emit(message Message) {
	select {
	case s.messages <- message:
	case <-s.ctx.Done():
	}
}
