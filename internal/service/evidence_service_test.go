package service_test

import (
	"testing"

	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/domain"
	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/service"
)

func TestEvidenceService_GetRecommendations_AllCodes(t *testing.T) {
	svc := service.NewEvidenceService()

	codes := []domain.ReasonCode{
		domain.ReasonCodeFraud,
		domain.ReasonCodeNotReceived,
		domain.ReasonCodeNotAsDescribed,
		domain.ReasonCodeDuplicate,
		domain.ReasonCodeCreditNotProcessed,
		domain.ReasonCodeUnrecognized,
	}

	for _, rc := range codes {
		recs := svc.GetRecommendations(rc)
		if len(recs) == 0 {
			t.Errorf("GetRecommendations(%s) returned empty list", rc)
		}
	}
}

func TestEvidenceService_GetRecommendations_UnknownCode(t *testing.T) {
	svc := service.NewEvidenceService()

	recs := svc.GetRecommendations("UNKNOWN_CODE")
	if recs == nil {
		t.Error("GetRecommendations(unknown) should return empty slice, not nil")
	}
	if len(recs) != 0 {
		t.Errorf("GetRecommendations(unknown) len = %d, want 0", len(recs))
	}
}

func TestEvidenceService_GetRecommendations_FraudContains3DS(t *testing.T) {
	svc := service.NewEvidenceService()

	recs := svc.GetRecommendations(domain.ReasonCodeFraud)
	found := false
	for _, r := range recs {
		if r.Type == "three_ds_auth" {
			found = true
			break
		}
	}
	if !found {
		t.Error("GetRecommendations(F) should contain three_ds_auth recommendation")
	}
}

func TestEvidenceService_GetRecommendations_NRContainsTracking(t *testing.T) {
	svc := service.NewEvidenceService()

	recs := svc.GetRecommendations(domain.ReasonCodeNotReceived)
	found := false
	for _, r := range recs {
		if r.Type == "tracking_number" {
			found = true
			break
		}
	}
	if !found {
		t.Error("GetRecommendations(NR) should contain tracking_number recommendation")
	}
}

func TestEvidenceService_GetRecommendations_CNPContainsRefundID(t *testing.T) {
	svc := service.NewEvidenceService()

	recs := svc.GetRecommendations(domain.ReasonCodeCreditNotProcessed)
	found := false
	for _, r := range recs {
		if r.Type == "refund_transaction_id" {
			found = true
			break
		}
	}
	if !found {
		t.Error("GetRecommendations(CNP) should contain refund_transaction_id recommendation")
	}
}

func TestEvidenceService_GetRecommendations_PriorityFieldSet(t *testing.T) {
	svc := service.NewEvidenceService()

	codes := []domain.ReasonCode{
		domain.ReasonCodeFraud,
		domain.ReasonCodeNotReceived,
		domain.ReasonCodeNotAsDescribed,
		domain.ReasonCodeDuplicate,
		domain.ReasonCodeCreditNotProcessed,
		domain.ReasonCodeUnrecognized,
	}

	for _, rc := range codes {
		recs := svc.GetRecommendations(rc)
		for _, r := range recs {
			if r.Priority == "" {
				t.Errorf("GetRecommendations(%s) has recommendation with empty priority: %s", rc, r.Type)
			}
			if r.Priority != "high" && r.Priority != "medium" && r.Priority != "low" {
				t.Errorf("GetRecommendations(%s) has invalid priority %q for %s", rc, r.Priority, r.Type)
			}
		}
	}
}
