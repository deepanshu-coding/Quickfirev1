
package api

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"time"

	"github.com/enalisis/quickfire/internal/deltaclient"
	"github.com/enalisis/quickfire/internal/quickfire"
)

const (
	priceFreshnessLimit = 10 * time.Second
	priceStreamInterval = 250 * time.Millisecond
)

// Server exposes QuickFire settings, order, activity and market-price APIs.
type Server struct {
	qf   *quickfire.Service
	mux  *http.ServeMux
	feed *deltaclient.MarketFeed
}

// New retains the existing constructor for compatibility with main.go.
func New(qf *quickfire.Service) *Server {
	s := &Server{
		qf:  qf,
		mux: http.NewServeMux(),
	}
	s.routes()
	return s
}

// SetMarketFeed attaches the live Delta market feed.
// Call this from main.go after creating and starting the feed.
func (s *Server) SetMarketFeed(feed *deltaclient.MarketFeed) {
	s.feed = feed
}

func (s *Server) Handler() http.Handler {
	return withCORS(s.mux)
}

func (s *Server) routes() {
	s.mux.HandleFunc("/api/health", s.handleHealth)
	s.mux.HandleFunc("/api/quick/settings", s.handleSettings)
	s.mux.HandleFunc("/api/quick/fire", s.handleFire)
	s.mux.HandleFunc("/api/activity", s.handleActivity)

	// New live-price endpoints.
	s.mux.HandleFunc("/api/price", s.handlePrice)
	s.mux.HandleFunc("/api/price/stream", s.handlePriceStream)

	webRoot, err := fs.Sub(webFS, "web")
	if err == nil {
		s.mux.Handle("/", http.FileServer(http.FS(webRoot)))
	}
}

func withCORS(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		h.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"error": msg,
	})
}

func (s *Server) latestPrice() (deltaclient.PriceSnapshot, bool) {
	if s.feed == nil {
		return deltaclient.PriceSnapshot{}, false
	}

	snapshot, ok := s.feed.Latest()
	if !ok || snapshot.Price <= 0 {
		return deltaclient.PriceSnapshot{}, false
	}

	age := time.Since(snapshot.ReceivedAt)
	if age < 0 || age > priceFreshnessLimit {
		return snapshot, false
	}

	return snapshot, true
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	snapshot, fresh := s.latestPrice()

	response := map[string]interface{}{
		"status":      "ok",
		"time":        time.Now(),
		"dry_run":     s.qf.IsDryRun(),
		"symbol":      s.qf.ProductSymbol(),
		"price_fresh": fresh,
	}

	if snapshot.Price > 0 {
		response["market_price"] = snapshot.Price
		response["price_received_at"] = snapshot.ReceivedAt
	}

	writeJSON(w, response)
}

// handlePrice returns the latest market price and its freshness status.
func (s *Server) handlePrice(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "use GET")
		return
	}

	snapshot, fresh := s.latestPrice()

	response := map[string]interface{}{
		"symbol":  s.qf.ProductSymbol(),
		"fresh":   fresh,
		"updated": time.Now(),
	}

	if snapshot.Price > 0 {
		response["price"] = snapshot.Price
		response["received_at"] = snapshot.ReceivedAt
	}

	if !fresh {
		response["status"] = "waiting_for_fresh_price"
	} else {
		response["status"] = "live"
	}

	writeJSON(w, response)
}

// handlePriceStream streams price updates to the dashboard using SSE.
func (s *Server) handlePriceStream(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "use GET")
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming is not supported")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	ticker := time.NewTicker(priceStreamInterval)
	defer ticker.Stop()

	var lastReceivedAt time.Time
	lastFresh := false

	sendEvent := func(event string, payload interface{}) bool {
		data, err := json.Marshal(payload)
		if err != nil {
			return false
		}

		if _, err := fmt.Fprintf(
			w,
			"event: %s\ndata: %s\n\n",
			event,
			data,
		); err != nil {
			return false
		}

		flusher.Flush()
		return true
	}

	// Send initial connection status immediately.
	snapshot, fresh := s.latestPrice()

	if fresh {
		if !sendEvent("price", snapshot) {
			return
		}
		lastReceivedAt = snapshot.ReceivedAt
	} else {
		if !sendEvent("stale", map[string]interface{}{
			"symbol": s.qf.ProductSymbol(),
			"status": "waiting_for_fresh_price",
		}) {
			return
		}
	}

	lastFresh = fresh

	for {
		select {
		case <-r.Context().Done():
			return

		case <-ticker.C:
			snapshot, fresh := s.latestPrice()

			if fresh {
				if !snapshot.ReceivedAt.Equal(lastReceivedAt) {
					if !sendEvent("price", snapshot) {
						return
					}
					lastReceivedAt = snapshot.ReceivedAt
				}
			} else if lastFresh {
				if !sendEvent("stale", map[string]interface{}{
					"symbol": s.qf.ProductSymbol(),
					"status": "price_is_stale",
				}) {
					return
				}
			}

			lastFresh = fresh
		}
	}
}

// handleSettings gets/saves the saved lot, leverage, TP distance and
// support/resistance levels.
func (s *Server) handleSettings(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, s.qf.GetSettings())

	case http.MethodPost:
		var set quickfire.Settings

		if err := json.NewDecoder(r.Body).Decode(&set); err != nil {
			writeError(
				w,
				http.StatusBadRequest,
				"invalid JSON body: "+err.Error(),
			)
			return
		}

		if err := s.qf.SaveSettings(set); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		writeJSON(w, s.qf.GetSettings())

	default:
		writeError(w, http.StatusMethodNotAllowed, "use GET or POST")
	}
}

// handleFire preserves the existing request format.
// Once a market feed is attached, the backend uses its fresh price
// instead of trusting the browser's submitted entry_price.
func (s *Server) handleFire(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "use POST")
		return
	}

	var body struct {
		EntryPrice float64 `json:"entry_price"`
		Side       string  `json:"side"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(
			w,
			http.StatusBadRequest,
			"invalid JSON body: "+err.Error(),
		)
		return
	}

	entryPrice := body.EntryPrice

	// If the feed is configured, never fire using a stale or missing price.
	if s.feed != nil {
		snapshot, fresh := s.latestPrice()
		if !fresh {
			writeError(
				w,
				http.StatusServiceUnavailable,
				"live market price is unavailable or stale; order not sent",
			)
			return
		}

		entryPrice = snapshot.Price
	}

	result, err := s.qf.Fire(body.Side, entryPrice)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, result)
}

func (s *Server) handleActivity(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "use GET")
		return
	}

	writeJSON(w, s.qf.Activity())
}
