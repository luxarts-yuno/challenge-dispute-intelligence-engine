package domain

import "time"

type DeliveryStatus string

const (
	DeliveryStatusPending   DeliveryStatus = "pending"
	DeliveryStatusShipped   DeliveryStatus = "shipped"
	DeliveryStatusDelivered DeliveryStatus = "delivered"
	DeliveryStatusFailed    DeliveryStatus = "failed"
)

type Currency string

const (
	CurrencyBRL Currency = "BRL"
	CurrencyCOP Currency = "COP"
	CurrencyMXN Currency = "MXN"
)

type Country string

const (
	CountryBrazil   Country = "BR"
	CountryColombia Country = "CO"
	CountryMexico   Country = "MX"
)

type Category string

const (
	CategoryElectronics Category = "Electronics"
	CategoryAccessories Category = "Accessories"
	CategoryHomeGoods   Category = "Home Goods"
)

type Transaction struct {
	TransactionID  string         `json:"transaction_id"`
	CustomerID     string         `json:"customer_id"`
	Amount         float64        `json:"amount"` // USD equivalent
	Currency       Currency       `json:"currency"`
	Country        Country        `json:"country"`
	Category       Category       `json:"product_category"`
	Timestamp      time.Time      `json:"timestamp"`
	DeliveryStatus DeliveryStatus `json:"delivery_status"`
}
