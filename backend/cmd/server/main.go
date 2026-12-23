// EnaLisis QuickFire backend — entry price + one tap in, a bracket
// market order (TP + SL) out on Delta Exchange, as fast as the network
// allows. No auto strategy, no polling loop — just the panel.
//
// Run locally:
//
//	cp .env.example .env   # fill in DELTA_API_KEY / DELTA_API_SECRET
//	go run ./cmd/server
package main

import (
	"net"
	"log"
	"net/http"
	"strconv"

	"github.com/enalisis/quickfire/internal/api"
	"github.com/enalisis/quickfire/internal/config"
	"github.com/enalisis/quickfire/internal/deltaclient"
	"github.com/enalisis/quickfire/internal/quickfire"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	rest := deltaclient.New(cfg.BaseURL, cfg.APIKey, cfg.APISecret)
	qf := quickfire.New(cfg, rest)

	if cfg.DryRun {
		log.Println("=====================================================")
		log.Println(" DRY_RUN=true — fires will be logged but NO live")
		log.Println(" orders will be sent to Delta Exchange.")
		log.Println(" Set DRY_RUN=false in .env when you're ready to go live.")
		log.Println("=====================================================")
	}

	if err := qf.Init(); err != nil {
		log.Fatalf("startup error: %v", err)
	}

	srv := api.New(qf)

	addr := net.JoinHostPort(cfg.HTTPHost, strconv.Itoa(cfg.HTTPPort))
	log.Printf("EnaLisis QuickFire backend listening on http://localhost%s (symbol=%s, env=%s, dry_run=%v)",
		addr, cfg.ProductSymbol, cfg.Environment, cfg.DryRun)
	log.Fatal(http.ListenAndServe(addr, srv.Handler()))
}
