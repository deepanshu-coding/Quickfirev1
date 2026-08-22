package deltaclient

// Product is a trimmed view of the /v2/products/{symbol} response.
type Product struct {
	ID     int    `json:"id"`
	Symbol string `json:"symbol"`
}

// Order mirrors the order object returned by /v2/orders.
type Order struct {
	ID            int64  `json:"id"`
	ProductID     int    `json:"product_id"`
	ProductSymbol string `json:"product_symbol"`
	Size          int    `json:"size"`
	Side          string `json:"side"`
	OrderType     string `json:"order_type"`
	State         string `json:"state"`
	ClientOrderID string `json:"client_order_id"`
	CreatedAt     string `json:"created_at"`
}

// CreateOrderRequest is the body for POST /v2/orders.
// The Bracket* fields are optional: when set alongside a market/limit
// order, Delta Exchange attaches a take-profit + stop-loss pair to the
// resulting position as soon as this order fills (bracket orders). Only
// mark/last-traded price can be used as the trigger source for the
// bracket legs.
type CreateOrderRequest struct {
	ProductID     int    `json:"product_id"`
	Size          int    `json:"size"`
	Side          string `json:"side"`       // "buy" | "sell"
	OrderType     string `json:"order_type"` // "market_order" | "limit_order"
	ClientOrderID string `json:"client_order_id,omitempty"`

	// Bracket (TP/SL) legs attached to this order's resulting position.
	BracketTakeProfitPrice   string `json:"bracket_take_profit_price,omitempty"`
	BracketStopLossPrice     string `json:"bracket_stop_loss_price,omitempty"`
	BracketStopTriggerMethod string `json:"bracket_stop_trigger_method,omitempty"`
}

// apiEnvelope is the generic Delta Exchange response wrapper.
type apiEnvelope struct {
	Success bool            `json:"success"`
	Result  interface{}     `json:"result"`
	Error   *apiErrorDetail `json:"error,omitempty"`
}

type apiErrorDetail struct {
	Code    string                 `json:"code"`
	Context map[string]interface{} `json:"context,omitempty"`
}
