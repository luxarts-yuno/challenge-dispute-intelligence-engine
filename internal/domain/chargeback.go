package domain

import "time"

type ReasonCode string

const (
	ReasonCodeFraud              ReasonCode = "F"
	ReasonCodeNotReceived        ReasonCode = "NR"
	ReasonCodeNotAsDescribed     ReasonCode = "NAD"
	ReasonCodeDuplicate          ReasonCode = "D"
	ReasonCodeCreditNotProcessed ReasonCode = "CNP"
	ReasonCodeUnrecognized       ReasonCode = "U"
)

type Evidence struct {
	DeliveryConfirmation bool   `json:"delivery_confirmation"`
	CustomerServiceNotes bool   `json:"customer_service_notes"`
	ProductPhotos        bool   `json:"product_photos"`
	RefundTransactionID  string `json:"refund_transaction_id,omitempty"`
	TrackingNumber       string `json:"tracking_number,omitempty"`
	ThreeDSAuth          bool   `json:"three_ds_auth"`
}

type Chargeback struct {
	ChargebackID    string      `json:"chargeback_id"`
	TransactionID   string      `json:"transaction_id"`
	ReasonCode      ReasonCode  `json:"reason_code"`
	DisputeDate     time.Time   `json:"dispute_date"`
	DeadlineDate    time.Time   `json:"deadline_date"`
	Evidence        Evidence    `json:"evidence"`
	WinnabilityScore float64   `json:"winnability_score,omitempty"`
	PriorityScore   float64    `json:"priority_score,omitempty"`
	Transaction     *Transaction `json:"transaction,omitempty"`
}
