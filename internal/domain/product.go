package domain

// Product represents a product in the catalog
type Product struct {
	Category string  `json:"category"`
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Price    float64 `json:"price"`
}
