package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config holds every runtime setting the QuickFire backend needs. Values
// come from environment variables so the whole thing runs from a single
// .env file with no code changes.
type Config struct {
	// Delta Exchange credentials
	APIKey    string
	APISecret string

	// "prod" -> https://api.india.delta.exchange
	// "testnet" -> https://cdn-ind.testnet.deltaex.org
	Environment string
	BaseURL     string

	// Trading
	ProductSymbol string // e.g. BTCUSD
	ProductID     int    // resolved at startup via /v2/products/{symbol} if 0

	// Quick Fire defaults — all of these are editable from the UI/app and
	// persisted to quickfire_settings.json after the first save, so these
	// env values only matter on a fresh install.
	OrderSizeUnit int     // contracts per order (lot)
	Leverage      int     // applied to the product on save
	TPPoints      float64 // take-profit distance from entry, in points
	SRBufferPts   float64 // extra points beyond support/resistance for the SL

	// Server
	HTTPHost string
	HTTPPort int

	// Safety
	DryRun bool // if true, fires are logged but no live order is sent
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func getEnvFloat(key string, fallback float64) float64 {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.ParseFloat(v, 64); err == nil {
			return n
		}
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	if v := os.Getenv(key); v != "" {
		v = strings.ToLower(strings.TrimSpace(v))
		return v == "1" || v == "true" || v == "yes"
	}
	return fallback
}

// Load reads configuration from environment variables (see .env.example).
func Load() (*Config, error) {
	cfg := &Config{
		APIKey:        os.Getenv("DELTA_API_KEY"),
		APISecret:     os.Getenv("DELTA_API_SECRET"),
		Environment:   getEnv("DELTA_ENV", "prod"),
		ProductSymbol: getEnv("PRODUCT_SYMBOL", "BTCUSD"),
		ProductID:     getEnvInt("PRODUCT_ID", 0),

		OrderSizeUnit: getEnvInt("ORDER_SIZE", 1),
		Leverage:      getEnvInt("LEVERAGE", 10),
		TPPoints:      getEnvFloat("TP_POINTS", 50),
		SRBufferPts:   getEnvFloat("SR_BUFFER_POINTS", 10),

		HTTPPort: getEnvInt("HTTP_PORT", 8080),
		HTTPHost: getEnv("HTTP_HOST", "127.0.0.1"),
		DryRun:   getEnvBool("DRY_RUN", true),
	}

	if cfg.APIKey == "" || cfg.APISecret == "" {
		return nil, fmt.Errorf("DELTA_API_KEY and DELTA_API_SECRET must be set (see .env.example)")
	}

	switch cfg.Environment {
	case "testnet":
		cfg.BaseURL = "https://cdn-ind.testnet.deltaex.org"
	default:
		cfg.BaseURL = "https://api.india.delta.exchange"
	}

	return cfg, nil
}
