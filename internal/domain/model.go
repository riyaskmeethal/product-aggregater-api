package domain

type Product struct {
	ProductID string  `json:"product_id"`
	Sku       string  `json:"sku"`
	Name      string  `json:"name"`
	Price     float64 `json:"price"`
	Currency  string  `json:"currency"`
	Provider  string  `json:"provider"`
}
