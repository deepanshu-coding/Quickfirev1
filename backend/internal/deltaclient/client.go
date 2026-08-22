package deltaclient

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

// Client is a low-latency signed REST client for the Delta Exchange v2 API.
//
// Latency notes:
//   - a single, long-lived *http.Client with a tuned Transport is reused
//     for every call so TCP/TLS handshakes are amortized (keep-alive).
//   - timestamps are generated right before signing, as close to the wire
//     as possible, to avoid the 5-second signature window under load.
type Client struct {
	baseURL string
	apiKey  string
	secret  string
	http    *http.Client
}

func New(baseURL, apiKey, secret string) *Client {
	transport := &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 20,
		IdleConnTimeout:     90 * time.Second,
		ForceAttemptHTTP2:   true,
	}
	return &Client{
		baseURL: baseURL,
		apiKey:  apiKey,
		secret:  secret,
		http: &http.Client{
			Transport: transport,
			Timeout:   5 * time.Second, // matches Delta's 5s signature window
		},
	}
}

func (c *Client) sign(method, path, query, body string) (string, string) {
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	msg := method + ts + path + query + body
	mac := hmac.New(sha256.New, []byte(c.secret))
	mac.Write([]byte(msg))
	return ts, hex.EncodeToString(mac.Sum(nil))
}

// do executes a signed request. path must start with "/v2/...".
// query, if non-empty, must start with "?".
func (c *Client) do(method, path, query string, body []byte, out interface{}) error {
	bodyStr := ""
	if body != nil {
		bodyStr = string(body)
	}
	ts, sig := c.sign(method, path, query, bodyStr)

	req, err := http.NewRequest(method, c.baseURL+path+query, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "enalisis-quickfire-go/1.0")
	req.Header.Set("api-key", c.apiKey)
	req.Header.Set("signature", sig)
	req.Header.Set("timestamp", ts)

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("delta api request failed: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var env apiEnvelope
	if out != nil {
		env.Result = out
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return fmt.Errorf("decode response (status %d): %w — body: %s", resp.StatusCode, err, string(raw))
	}
	if !env.Success {
		if env.Error != nil {
			return fmt.Errorf("delta api error [%s]: %v", env.Error.Code, env.Error.Context)
		}
		return fmt.Errorf("delta api call unsuccessful (status %d): %s", resp.StatusCode, string(raw))
	}
	return nil
}

// GetProductBySymbol resolves a product symbol (e.g. "BTCUSD") to its product ID.
func (c *Client) GetProductBySymbol(symbol string) (*Product, error) {
	var p Product
	if err := c.do(http.MethodGet, "/v2/products/"+symbol, "", nil, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

// PlaceOrder submits a new order (market or limit), optionally with a
// bracket TP/SL pair attached.
func (c *Client) PlaceOrder(req CreateOrderRequest) (*Order, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	var order Order
	if err := c.do(http.MethodPost, "/v2/orders", "", body, &order); err != nil {
		return nil, err
	}
	return &order, nil
}

// SetLeverage changes the leverage used for a product.
func (c *Client) SetLeverage(productID, leverage int) error {
	body, err := json.Marshal(map[string]interface{}{"leverage": leverage})
	if err != nil {
		return err
	}
	return c.do(http.MethodPost, fmt.Sprintf("/v2/products/%d/orders/leverage", productID), "", body, nil)
}
