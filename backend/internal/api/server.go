package api

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"time"

	"github.com/enalisis/quickfire/internal/quickfire"
)

// Server exposes the QuickFire settings + fire endpoints over plain HTTP,
// and serves the built-in web UI at "/".
type Server struct {
	qf  *quickfire.Service
	mux *http.ServeMux
}

func New(qf *quickfire.Service) *Server {
	s := &Server{qf: qf, mux: http.NewServeMux()}
	s.routes()
	return s
}

func (s *Server) Handler() http.Handler {
	return withCORS(s.mux)
}

func (s *Server) routes() {
	s.mux.HandleFunc("/api/health", s.handleHealth)
	s.mux.HandleFunc("/api/quick/settings", s.handleSettings)
	s.mux.HandleFunc("/api/quick/fire", s.handleFire)
	s.mux.HandleFunc("/api/activity", s.handleActivity)

	// Serve the built-in web UI so `go run ./cmd/server` is the only step
	// needed — open http://localhost:<port> and the panel is right there.
	webRoot, err := fs.Sub(webFS, "web")
	if err == nil {
		s.mux.Handle("/", http.FileServer(http.FS(webRoot)))
	}
}

func withCORS(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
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
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]interface{}{
		"status":  "ok",
		"time":    time.Now(),
		"dry_run": s.qf.IsDryRun(),
		"symbol":  s.qf.ProductSymbol(),
	})
}

// handleSettings gets/saves the saved lot, leverage, TP distance, and
// support/resistance levels.
func (s *Server) handleSettings(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, s.qf.GetSettings())
	case http.MethodPost:
		var set quickfire.Settings
		if err := json.NewDecoder(r.Body).Decode(&set); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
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

// handleFire is the manual scalping trigger: entry price + side in,
// bracket order out, as fast as the network round-trip allows.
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
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	result, err := s.qf.Fire(body.Side, body.EntryPrice)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, result)
}

func (s *Server) handleActivity(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.qf.Activity())
}
