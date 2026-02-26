package service

import "github.com/luxarts/challenge-dispute-intelligence-engine/internal/domain"

type EvidenceRecommendation struct {
	Type        string `json:"type"`
	Description string `json:"description"`
	Priority    string `json:"priority"` // high, medium, low
}

var evidenceMap = map[domain.ReasonCode][]EvidenceRecommendation{
	domain.ReasonCodeFraud: {
		{Type: "delivery_confirmation", Description: "Proof of delivery to the cardholder's registered address", Priority: "high"},
		{Type: "three_ds_auth", Description: "3DS authentication logs proving the cardholder authorized the transaction", Priority: "high"},
		{Type: "ip_address_match", Description: "IP address at purchase time matching the billing address location", Priority: "medium"},
		{Type: "customer_communication", Description: "Any prior communication where customer acknowledged the purchase", Priority: "medium"},
	},
	domain.ReasonCodeNotReceived: {
		{Type: "tracking_number", Description: "Carrier tracking number showing shipment progress", Priority: "high"},
		{Type: "delivery_confirmation", Description: "Delivery confirmation with recipient signature", Priority: "high"},
		{Type: "carrier_confirmation", Description: "Official carrier confirmation of successful delivery", Priority: "high"},
		{Type: "delivery_photo", Description: "Photo proof of package at delivery address", Priority: "medium"},
	},
	domain.ReasonCodeNotAsDescribed: {
		{Type: "product_photos", Description: "Photos of the product at the time of shipment", Priority: "high"},
		{Type: "return_policy", Description: "Return policy acknowledgment signed or accepted by customer", Priority: "high"},
		{Type: "cs_transcript", Description: "Customer service transcript showing the issue was addressed", Priority: "medium"},
		{Type: "product_description", Description: "Original product listing/description at the time of purchase", Priority: "medium"},
	},
	domain.ReasonCodeDuplicate: {
		{Type: "separate_order_ids", Description: "Proof that each charge corresponds to a distinct order ID", Priority: "high"},
		{Type: "order_details", Description: "Itemized order details showing different products or delivery addresses", Priority: "high"},
		{Type: "transaction_logs", Description: "Payment processor logs showing two separate authorization events", Priority: "medium"},
	},
	domain.ReasonCodeCreditNotProcessed: {
		{Type: "refund_transaction_id", Description: "Refund transaction ID from the payment processor", Priority: "high"},
		{Type: "refund_date", Description: "Timestamp of the refund showing it was processed before the dispute", Priority: "high"},
		{Type: "bank_confirmation", Description: "Bank or payment processor confirmation of the refund", Priority: "high"},
	},
	domain.ReasonCodeUnrecognized: {
		{Type: "descriptor_explanation", Description: "Explanation of the merchant descriptor shown on card statements", Priority: "high"},
		{Type: "purchase_confirmation", Description: "Purchase confirmation email sent to the customer at the time of transaction", Priority: "high"},
		{Type: "customer_account", Description: "Customer account activity showing the order was placed and accessed", Priority: "medium"},
	},
}

type EvidenceService interface {
	GetRecommendations(reasonCode domain.ReasonCode) []EvidenceRecommendation
}

type evidenceService struct{}

func NewEvidenceService() EvidenceService {
	return &evidenceService{}
}

func (s *evidenceService) GetRecommendations(reasonCode domain.ReasonCode) []EvidenceRecommendation {
	recs, ok := evidenceMap[reasonCode]
	if !ok {
		return []EvidenceRecommendation{}
	}
	return recs
}
