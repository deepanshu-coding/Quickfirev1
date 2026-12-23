// Package quickfire implements the entire product requirement in one
// place: save lot/leverage/TP-distance/support/resistance once, then fire
// a market entry with a bracket TP/SL attached the instant BUY or SELL is
// tapped.
//
//   - BUY  -> SL is placed at Support (minus a small buffer), TP is
//     Entry + TPPoints.
//   - SELL -> SL is placed at Resistance (plus a small buffer), TP is
//     Entry - TPPoints.
//
// Nothing here watches the market or fires on its own — every trade is a
// direct result of a button press, kept as close to pure network
// round-trip latency as possible.
package quickfire

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/enalisis/quickfire/internal/config"
	"github.com/enalisis/quickfire/internal/deltaclient"
)

const settingsFile = "quickfire_settings.json"

// Settings is everything the panel needs that isn't the entry price
// itself. Saved once from the UI/app; after that, firing a trade only
// needs the entry price + a BUY/SELL tap. Persisted to a local JSON file
// so it survives restarts without touching .env.
type Settings struct {
	Lots       int     `json:"lots"`       // order size, in contracts
	Leverage   int     `json:"leverage"`   // applied to the product on save
	TPPoints   float64 `json:"tp_points"`  // take-profit distance from entry, in points
	SRBuffer   float64 `json:"sr_buffer"`  // extra points beyond support/resistance for the SL
	Support    float64 `json:"support"`    // SL reference for BUY
	Resistance float64 `json:"resistance"` // SL reference for SELL
}

// ActivityEntry is one line in the live activity log shown in the UI/app.
type ActivityEntry struct {
	Time    time.Time `json:"time"`
	Level   string    `json:"level"` // info | order | error
	Message string    `json:"message"`
}

// FireResult is returned to the caller after firing a bracket order.
type FireResult struct {
	Side      string  `json:"side"`
	Entry     float64 `json:"entry"`
	TP        float64 `json:"tp"`
	SL        float64 `json:"sl"`
	Size      int     `json:"size"`
	OrderID   int64   `json:"order_id"`
	State     string  `json:"state"`
	LatencyMs float64 `json:"latency_ms"`
	DryRun    bool    `json:"dry_run"`
}

// Service ties the saved settings + Delta client + activity log together.
type Service struct {
	cfg  *config.Config
	rest *deltaclient.Client

	productID int32 // resolved once at startup, read atomically on the hot path

	mu       sync.RWMutex
	settings Settings

	logMu    sync.RWMutex
	activity []ActivityEntry
}

func New(cfg *config.Config, rest *deltaclient.Client) *Service {
	s := &Service{cfg: cfg, rest: rest}

	// Seed defaults from .env, then overlay whatever was last saved.
	s.settings = Settings{
		Lots:     cfg.OrderSizeUnit,
		Leverage: cfg.Leverage,
		TPPoints: cfg.TPPoints,
		SRBuffer: cfg.SRBufferPts,
	}
	if data, err := os.ReadFile(settingsFile); err == nil {
		var saved Settings
		if json.Unmarshal(data, &saved) == nil {
			s.settings = saved
		}
	}
	return s
}

// Init resolves the configured product symbol to its numeric product ID.
func (s *Service) Init() error {
	if s.cfg.ProductID > 0 {
		atomic.StoreInt32(&s.productID, int32(s.cfg.ProductID))
		return nil
	}
	p, err := s.rest.GetProductBySymbol(s.cfg.ProductSymbol)
	if err != nil {
		return fmt.Errorf("resolve product %s: %w", s.cfg.ProductSymbol, err)
	}
	atomic.StoreInt32(&s.productID, int32(p.ID))
	s.Log("info", fmt.Sprintf("resolved %s -> product_id=%d", s.cfg.ProductSymbol, p.ID))
	return nil
}

// IsDryRun reports whether fires are simulated instead of sent live.
func (s *Service) IsDryRun() bool { return s.cfg.DryRun }

// ProductSymbol returns the configured trading symbol (e.g. "BTCUSD").
func (s *Service) ProductSymbol() string { return s.cfg.ProductSymbol }

// GetSettings returns the currently saved Quick Fire settings.
func (s *Service) GetSettings() Settings {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.settings
}

// SaveSettings persists new settings to disk and, if leverage changed,
// pushes it to Delta Exchange right away so the next fire uses it.
func (s *Service) SaveSettings(set Settings) error {
	if set.Lots <= 0 {
		return fmt.Errorf("lots must be > 0")
	}
	if set.Leverage <= 0 {
		return fmt.Errorf("leverage must be > 0")
	}
	if set.TPPoints <= 0 {
		return fmt.Errorf("tp_points must be > 0")
	}

	s.mu.Lock()
	prevLeverage := s.settings.Leverage
	s.settings = set
	s.mu.Unlock()

	data, err := json.MarshalIndent(set, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(settingsFile, data, 0644); err != nil {
		return fmt.Errorf("save settings: %w", err)
	}

	if set.Leverage != prevLeverage && !s.cfg.DryRun {
		pid := int(atomic.LoadInt32(&s.productID))
		if err := s.rest.SetLeverage(pid, set.Leverage); err != nil {
			s.Log("error", "set leverage failed: "+err.Error())
			return fmt.Errorf("settings saved, but set leverage failed: %w", err)
		}
	}
	s.Log("info", fmt.Sprintf(
		"settings saved: lots=%d leverage=%dx tp=%.1fpts sr_buffer=%.1f support=%.1f resistance=%.1f",
		set.Lots, set.Leverage, set.TPPoints, set.SRBuffer, set.Support, set.Resistance))
	return nil
}

// Fire is the hot path for the BUY/SELL buttons. Lots, leverage, TP
// distance and support/resistance are already saved — this only needs
// the entry price and a side.
//
//   - "buy"  -> SL = Support - SRBuffer,    TP = entry + TPPoints
//   - "sell" -> SL = Resistance + SRBuffer, TP = entry - TPPoints
func (s *Service) Fire(side string, entryPrice float64) (*FireResult, error) {
	if entryPrice <= 0 {
		return nil, fmt.Errorf("entry price must be > 0")
	}
	if side != "buy" && side != "sell" {
		return nil, fmt.Errorf("side must be buy or sell")
	}

	set := s.GetSettings()
	if set.Lots <= 0 {
		return nil, fmt.Errorf("settings not configured — save lot/leverage/TP first")
	}

	var tp, sl float64
	if side == "buy" {
		if set.Support <= 0 {
			return nil, fmt.Errorf("support price not configured")
		}
		tp = entryPrice + set.TPPoints
		sl = set.Support - set.SRBuffer
	} else {
		if set.Resistance <= 0 {
			return nil, fmt.Errorf("resistance price not configured")
		}
		tp = entryPrice - set.TPPoints
		sl = set.Resistance + set.SRBuffer
	}

	req := deltaclient.CreateOrderRequest{
		ProductID:                int(atomic.LoadInt32(&s.productID)),
		Size:                     set.Lots,
		Side:                     side,
		OrderType:                "market_order",
		ClientOrderID:            fmt.Sprintf("quickfire_%d", time.Now().UnixNano()),
		BracketTakeProfitPrice:   formatPrice(tp),
		BracketStopLossPrice:     formatPrice(sl),
		BracketStopTriggerMethod: "last_traded_price",
	}

	start := time.Now()

	if s.cfg.DryRun {
		s.Log("order", fmt.Sprintf(
			"[DRY_RUN] %s fired: entry=%.2f size=%d TP=%s SL=%s",
			side, entryPrice, set.Lots, req.BracketTakeProfitPrice, req.BracketStopLossPrice))
		return &FireResult{
			Side: side, Entry: entryPrice, TP: tp, SL: sl, Size: set.Lots,
			State: "dry_run", DryRun: true,
			LatencyMs: float64(time.Since(start).Microseconds()) / 1000,
		}, nil
	}

	order, err := s.rest.PlaceOrder(req)
	latency := float64(time.Since(start).Microseconds()) / 1000
	if err != nil {
		s.Log("error", fmt.Sprintf(
			"%s order failed (entry=%.2f TP=%s SL=%s): %v",
			side, entryPrice, req.BracketTakeProfitPrice, req.BracketStopLossPrice, err))
		return nil, err
	}

	s.Log("order", fmt.Sprintf(
		"%s fired: id=%d entry=%.2f size=%d state=%s TP=%s SL=%s (%.1fms)",
		side, order.ID, entryPrice, set.Lots, order.State, req.BracketTakeProfitPrice, req.BracketStopLossPrice, latency))

	return &FireResult{
		Side: side, Entry: entryPrice, TP: tp, SL: sl, Size: set.Lots,
		OrderID: order.ID, State: order.State, LatencyMs: latency,
	}, nil
}
//auto activity cleaner
func (s *Service) Log(level, message string) {
	s.logMu.Lock()
	defer s.logMu.Unlock()

	now := time.Now()
	cutoff := now.Add(-time.Hour)

	// Remove activity entries older than one hour.
	kept := s.activity[:0]
	for _, entry := range s.activity {
		if entry.Time.After(cutoff) {
			kept = append(kept, entry)
		}
	}
	s.activity = kept

	// Add the new activity entry.
	s.activity = append(s.activity, ActivityEntry{
		Time:    now,
		Level:   level,
		Message: message,
	})

	// Keep the existing 300-entry safety limit.
	if len(s.activity) > 300 {
		s.activity = s.activity[len(s.activity)-300:]
	}
}
// Activity returns the log, most recent first.
func (s *Service) Activity() []ActivityEntry {
	s.logMu.RLock()
	defer s.logMu.RUnlock()
	out := make([]ActivityEntry, len(s.activity))
	copy(out, s.activity)
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}

func formatPrice(p float64) string {
	return fmt.Sprintf("%.2f", p)
}
