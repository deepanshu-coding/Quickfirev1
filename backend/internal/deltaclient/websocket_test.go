
package deltaclient

import (
	"testing"
	"time"
)

func TestHandleMessageUpdatesLatestPrice(t *testing.T) {
	feed := NewMarketFeed("", "BTCUSD")

	message := []byte(`{
		"type": "trades",
		"sy": "BTCUSD",
		"p": "72141.5",
		"t": 1775800366578410
	}`)

	if err := feed.handleMessage(message); err != nil {
		t.Fatalf("handleMessage returned error: %v", err)
	}

	got, ok := feed.Latest()
	if !ok {
		t.Fatal("expected latest price to be available")
	}

	if got.Symbol != "BTCUSD" {
		t.Errorf("symbol = %q, want BTCUSD", got.Symbol)
	}

	if got.Price != 72141.5 {
		t.Errorf("price = %v, want 72141.5", got.Price)
	}

	if got.ExchangeTS != 1775800366578410 {
		t.Errorf("exchange timestamp = %d", got.ExchangeTS)
	}

	if time.Since(got.ReceivedAt) > time.Second {
		t.Error("received timestamp is unexpectedly old")
	}
}

func TestHandleMessageIgnoresOtherSymbols(t *testing.T) {
	feed := NewMarketFeed("", "BTCUSD")

	message := []byte(`{
		"type": "trades",
		"sy": "ETHUSD",
		"p": "3000",
		"t": 1775800366578410
	}`)

	if err := feed.handleMessage(message); err == nil {
		t.Fatal("expected unrelated symbol to be ignored")
	}

	if _, ok := feed.Latest(); ok {
		t.Fatal("unexpected price stored for unrelated symbol")
	}
}

func TestHandleMessageRejectsInvalidPrice(t *testing.T) {
	feed := NewMarketFeed("", "BTCUSD")

	message := []byte(`{
		"type": "trades",
		"sy": "BTCUSD",
		"p": "invalid",
		"t": 1775800366578410
	}`)

	if err := feed.handleMessage(message); err == nil {
		t.Fatal("expected invalid price to be rejected")
	}

	if _, ok := feed.Latest(); ok {
		t.Fatal("invalid price must not be stored")
	}
}
