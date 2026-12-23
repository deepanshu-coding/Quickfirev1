
package deltaclient

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	DefaultPublicWebSocketURL = "wss://public-socket.india.delta.exchange"
	defaultReconnectDelay     = time.Second
	maxReconnectDelay         = 30 * time.Second
)

// PriceSnapshot contains the latest public trade received from Delta.
type PriceSnapshot struct {
	Symbol     string    `json:"symbol"`
	Price      float64   `json:"price"`
	ExchangeTS int64     `json:"exchange_timestamp"`
	ReceivedAt time.Time `json:"received_at"`
}

// MarketFeed maintains one persistent public WebSocket connection.
type MarketFeed struct {
	endpoint string
	symbol   string

	mu        sync.RWMutex
	latest    PriceSnapshot
	hasPrice  bool
	connected bool

	startOnce sync.Once
}

// NewMarketFeed creates a public market-data feed.
func NewMarketFeed(endpoint, symbol string) *MarketFeed {
	if endpoint == "" {
		endpoint = DefaultPublicWebSocketURL
	}

	return &MarketFeed{
		endpoint: endpoint,
		symbol:   strings.ToUpper(strings.TrimSpace(symbol)),
	}
}

// Start starts the feed in the background.
// The feed reconnects automatically until ctx is cancelled.
func (f *MarketFeed) Start(ctx context.Context) {
	f.startOnce.Do(func() {
		go f.run(ctx)
	})
}

// Latest returns the most recently received trade.
// Check ReceivedAt to determine whether the price is fresh.
func (f *MarketFeed) Latest() (PriceSnapshot, bool) {
	f.mu.RLock()
	defer f.mu.RUnlock()

	return f.latest, f.hasPrice
}

// Connected reports whether the WebSocket read loop is active.
func (f *MarketFeed) Connected() bool {
	f.mu.RLock()
	defer f.mu.RUnlock()

	return f.connected
}

func (f *MarketFeed) setConnected(connected bool) {
	f.mu.Lock()
	f.connected = connected
	f.mu.Unlock()
}

func (f *MarketFeed) setPrice(snapshot PriceSnapshot) {
	f.mu.Lock()
	f.latest = snapshot
	f.hasPrice = true
	f.mu.Unlock()
}

func (f *MarketFeed) run(ctx context.Context) {
	delay := defaultReconnectDelay

	for {
		if ctx.Err() != nil {
			f.setConnected(false)
			return
		}

		err := f.readConnection(ctx)
		f.setConnected(false)

		if ctx.Err() != nil {
			return
		}

		if err != nil {
			log.Printf("Delta market feed disconnected: %v", err)
		}

		log.Printf("Reconnecting Delta market feed in %s", delay)

		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}

		delay *= 2
		if delay > maxReconnectDelay {
			delay = maxReconnectDelay
		}
	}
}

func (f *MarketFeed) readConnection(ctx context.Context) error {
	dialer := websocket.Dialer{
		HandshakeTimeout: 10 * time.Second,
	}

	conn, _, err := dialer.DialContext(ctx, f.endpoint, nil)
	if err != nil {
		return err
	}

	defer conn.Close()

	stopClose := context.AfterFunc(ctx, func() {
		_ = conn.Close()
	})
	defer stopClose()

	conn.SetReadLimit(1 << 20)

	if err := conn.WriteJSON(map[string]interface{}{
		"type": "subscribe",
		"payload": map[string]interface{}{
			"channels": []map[string]interface{}{
				{
					"name":    "trades",
					"symbols": []string{f.symbol},
				},
			},
		},
	}); err != nil {
		return err
	}

	if err := conn.WriteJSON(map[string]string{
		"type": "enable_heartbeat",
	}); err != nil {
		return err
	}

	f.setConnected(true)
	log.Printf("Connected to Delta public feed for %s", f.symbol)

	for {
		if err := conn.SetReadDeadline(time.Now().Add(70 * time.Second)); err != nil {
			return err
		}

		_, message, err := conn.ReadMessage()
		if err != nil {
			return err
		}

		if err := f.handleMessage(message); err != nil {
			// Ignore heartbeat, subscription acknowledgements,
			// and messages that are not trade updates.
			if !errors.Is(err, errIgnoredMessage) {
				log.Printf("Delta trade message ignored: %v", err)
			}
		}
	}
}

var errIgnoredMessage = errors.New("not a BTCUSD trade update")

func (f *MarketFeed) handleMessage(message []byte) error {
	var msg struct {
		Type   string `json:"type"`
		Symbol string `json:"sy"`
		Price  string `json:"p"`
		Time   int64  `json:"t"`
	}

	if err := json.Unmarshal(message, &msg); err != nil {
		return err
	}

	if msg.Type != "trades" || !strings.EqualFold(msg.Symbol, f.symbol) {
		return errIgnoredMessage
	}

	price, err := strconv.ParseFloat(msg.Price, 64)
	if err != nil || price <= 0 {
		return errors.New("invalid trade price")
	}

	f.setPrice(PriceSnapshot{
		Symbol:     f.symbol,
		Price:      price,
		ExchangeTS: msg.Time,
		ReceivedAt: time.Now(),
	})

	return nil
}
