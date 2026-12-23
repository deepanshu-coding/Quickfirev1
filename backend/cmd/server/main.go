
// EnaLisis QuickFire backend — live market price + one-tap bracket orders.
package main

import (
	"context"
	"log"
	"net"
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

	// Initialize the existing Delta REST client and QuickFire service.
	rest := deltaclient.New(cfg.BaseURL, cfg.APIKey, cfg.APISecret)
	qf := quickfire.New(cfg, rest)

	if cfg.DryRun {
		log.Println("=====================================================")
		log.Println(" DRY_RUN=true — fires will be logged but NO live")
		log.Println(" orders will be sent to Delta Exchange.")
		log.Println("=====================================================")
	}

	// Resolve the configured Delta product before accepting requests.
	if err := qf.Init(); err != nil {
		log.Fatalf("startup error: %v", err)
	}

	// Start the persistent public Delta WebSocket market feed.
	feedContext, cancelFeed := context.WithCancel(context.Background())
	defer cancelFeed()

	feed := deltaclient.NewMarketFeed(
		deltaclient.DefaultPublicWebSocketURL,
		cfg.ProductSymbol,
	)
	feed.Start(feedContext)

	// Keep the existing API constructor and attach the feed separately.
	srv := api.New(qf)
	srv.SetMarketFeed(feed)

	addr := net.JoinHostPort(
		cfg.HTTPHost,
		strconv.Itoa(cfg.HTTPPort),
	)

	log.Printf(
		"EnaLisis QuickFire backend listening on http://%s (symbol=%s, env=%s, dry_run=%v)",
		addr,
		cfg.ProductSymbol,
		cfg.Environment,
		cfg.DryRun,
	)
	log.Printf("Delta public WebSocket feed started for %s", cfg.ProductSymbol)

	if err := http.ListenAndServe(addr, srv.Handler()); err != nil {
		log.Fatalf("HTTP server stopped: %v", err)
	}
}
