package domain

// OrderItem represents an item in an order
type OrderItem struct {
	ProductID string `json:"productId"`
	Quantity  int    `json:"quantity"`
}

// Order represents an order with products
type Order struct {
	ID       string      `json:"id"`
	Items    []OrderItem `json:"items"`
	Products []Product   `json:"products"`
}

// OrderReq represents a request to place a new order
type OrderReq struct {
	Items      []OrderItem `json:"items" binding:"required"`
	CouponCode string      `json:"couponCode,omitempty"`
}
