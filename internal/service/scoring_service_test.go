package service_test

import (
	"testing"
	"time"

	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/domain"
	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/service"
)

func makeCB(rc domain.ReasonCode, daysUntilDeadline int, ev domain.Evidence, amount float64) *domain.Chargeback {
	deadline := time.Now().Add(time.Duration(daysUntilDeadline) * 24 * time.Hour)
	cb := &domain.Chargeback{
		ChargebackID: "CB-TEST",
		ReasonCode:   rc,
		DeadlineDate: deadline,
		Evidence:     ev,
	}
	if amount > 0 {
		cb.Transaction = &domain.Transaction{
			TransactionID: "TXN-TEST",
			Amount:        amount,
		}
	}
	return cb
}

func TestScoringService_CalculateWinnability_BaseScoresByReasonCode(t *testing.T) {
	svc := service.NewScoringService()
	noEvidence := domain.Evidence{}

	tests := []struct {
		rc          domain.ReasonCode
		wantAtLeast float64
		wantAtMost  float64
	}{
		{domain.ReasonCodeDuplicate, 70, 100},
		{domain.ReasonCodeNotReceived, 65, 100},
		{domain.ReasonCodeCreditNotProcessed, 60, 100},
		{domain.ReasonCodeNotAsDescribed, 50, 100},
		{domain.ReasonCodeFraud, 35, 80},
		{domain.ReasonCodeUnrecognized, 30, 70},
	}

	for _, tt := range tests {
		cb := makeCB(tt.rc, 8, noEvidence, 0)
		score := svc.CalculateWinnability(cb)
		if score < tt.wantAtLeast || score > tt.wantAtMost {
			t.Errorf("CalculateWinnability(%s) = %.1f, want in [%.1f, %.1f]", tt.rc, score, tt.wantAtLeast, tt.wantAtMost)
		}
	}
}

func TestScoringService_CalculateWinnability_EvidenceBonuses(t *testing.T) {
	svc := service.NewScoringService()
	base := svc.CalculateWinnability(makeCB(domain.ReasonCodeNotReceived, 8, domain.Evidence{}, 0))

	withDelivery := svc.CalculateWinnability(makeCB(domain.ReasonCodeNotReceived, 8, domain.Evidence{DeliveryConfirmation: true}, 0))
	if withDelivery <= base {
		t.Errorf("DeliveryConfirmation should increase score: base=%.1f, with=%.1f", base, withDelivery)
	}

	with3DS := svc.CalculateWinnability(makeCB(domain.ReasonCodeFraud, 8, domain.Evidence{ThreeDSAuth: true}, 0))
	base3DS := svc.CalculateWinnability(makeCB(domain.ReasonCodeFraud, 8, domain.Evidence{}, 0))
	if with3DS <= base3DS {
		t.Errorf("ThreeDSAuth should increase score: base=%.1f, with=%.1f", base3DS, with3DS)
	}

	withTracking := svc.CalculateWinnability(makeCB(domain.ReasonCodeNotReceived, 8, domain.Evidence{TrackingNumber: "TRACK-123"}, 0))
	if withTracking <= base {
		t.Errorf("TrackingNumber should increase score: base=%.1f, with=%.1f", base, withTracking)
	}

	withRefund := svc.CalculateWinnability(makeCB(domain.ReasonCodeCreditNotProcessed, 8, domain.Evidence{RefundTransactionID: "REF-123"}, 0))
	baseRefund := svc.CalculateWinnability(makeCB(domain.ReasonCodeCreditNotProcessed, 8, domain.Evidence{}, 0))
	if withRefund <= baseRefund {
		t.Errorf("RefundTransactionID should increase score: base=%.1f, with=%.1f", baseRefund, withRefund)
	}

	withCS := svc.CalculateWinnability(makeCB(domain.ReasonCodeNotAsDescribed, 8, domain.Evidence{CustomerServiceNotes: true}, 0))
	baseCS := svc.CalculateWinnability(makeCB(domain.ReasonCodeNotAsDescribed, 8, domain.Evidence{}, 0))
	if withCS <= baseCS {
		t.Errorf("CustomerServiceNotes should increase score: base=%.1f, with=%.1f", baseCS, withCS)
	}

	withPhotos := svc.CalculateWinnability(makeCB(domain.ReasonCodeNotAsDescribed, 8, domain.Evidence{ProductPhotos: true}, 0))
	if withPhotos <= baseCS {
		t.Errorf("ProductPhotos should increase score: base=%.1f, with=%.1f", baseCS, withPhotos)
	}
}

func TestScoringService_CalculateWinnability_DeadlinePressure(t *testing.T) {
	svc := service.NewScoringService()
	ev := domain.Evidence{}

	scoreNormal := svc.CalculateWinnability(makeCB(domain.ReasonCodeFraud, 5, ev, 0))
	scoreUrgent := svc.CalculateWinnability(makeCB(domain.ReasonCodeFraud, 0, ev, 0))
	scoreComfort := svc.CalculateWinnability(makeCB(domain.ReasonCodeFraud, 8, ev, 0))

	if scoreUrgent >= scoreNormal {
		t.Errorf("Deadline < 1 day should lower score: urgent=%.1f, normal=%.1f", scoreUrgent, scoreNormal)
	}
	if scoreComfort <= scoreNormal {
		t.Errorf("Deadline > 7 days should boost score: comfort=%.1f, normal=%.1f", scoreComfort, scoreNormal)
	}
}

func TestScoringService_CalculateWinnability_AmountBonus(t *testing.T) {
	svc := service.NewScoringService()
	ev := domain.Evidence{}

	scoreLow := svc.CalculateWinnability(makeCB(domain.ReasonCodeFraud, 5, ev, 100))
	scoreMid := svc.CalculateWinnability(makeCB(domain.ReasonCodeFraud, 5, ev, 600))
	scoreHigh := svc.CalculateWinnability(makeCB(domain.ReasonCodeFraud, 5, ev, 1200))

	if scoreHigh <= scoreMid {
		t.Errorf("Amount >= 1000 should score higher than >= 500: high=%.1f, mid=%.1f", scoreHigh, scoreMid)
	}
	if scoreMid <= scoreLow {
		t.Errorf("Amount >= 500 should score higher than < 500: mid=%.1f, low=%.1f", scoreMid, scoreLow)
	}
}

func TestScoringService_CalculateWinnability_NilTransaction(t *testing.T) {
	svc := service.NewScoringService()
	cb := makeCB(domain.ReasonCodeFraud, 5, domain.Evidence{}, 0)
	cb.Transaction = nil

	score := svc.CalculateWinnability(cb)
	if score < 0 || score > 100 {
		t.Errorf("CalculateWinnability(nil tx) = %.1f, want in [0, 100]", score)
	}
}

func TestScoringService_CalculateWinnability_ScoreCappedAt100(t *testing.T) {
	svc := service.NewScoringService()
	ev := domain.Evidence{
		DeliveryConfirmation: true,
		ThreeDSAuth:          true,
		TrackingNumber:       "TRACK-123",
		CustomerServiceNotes: true,
		ProductPhotos:        true,
		RefundTransactionID:  "REF-123",
	}
	cb := makeCB(domain.ReasonCodeDuplicate, 10, ev, 2000)
	score := svc.CalculateWinnability(cb)
	if score > 100 {
		t.Errorf("CalculateWinnability() = %.1f, must not exceed 100", score)
	}
}

func TestScoringService_CalculateWinnability_ScoreFloorAt0(t *testing.T) {
	svc := service.NewScoringService()
	// Use a past deadline (negative days)
	past := time.Now().Add(-48 * time.Hour)
	cb := &domain.Chargeback{
		ReasonCode:   domain.ReasonCodeUnrecognized,
		DeadlineDate: past,
		Evidence:     domain.Evidence{},
	}
	score := svc.CalculateWinnability(cb)
	if score < 0 {
		t.Errorf("CalculateWinnability() = %.1f, must not be below 0", score)
	}
}

func TestScoringService_CalculatePriority_HighWinnabilityHighAmount(t *testing.T) {
	svc := service.NewScoringService()
	ev := domain.Evidence{DeliveryConfirmation: true, TrackingNumber: "T"}

	highPriority := makeCB(domain.ReasonCodeNotReceived, 1, ev, 1500) // high win + high amount + urgent
	lowPriority := makeCB(domain.ReasonCodeUnrecognized, 9, domain.Evidence{}, 10)

	pHigh := svc.CalculatePriority(highPriority)
	pLow := svc.CalculatePriority(lowPriority)

	if pHigh <= pLow {
		t.Errorf("CalculatePriority: high=%.1f should be > low=%.1f", pHigh, pLow)
	}
}

func TestScoringService_CalculatePriority_NilTransaction(t *testing.T) {
	svc := service.NewScoringService()
	cb := makeCB(domain.ReasonCodeFraud, 5, domain.Evidence{}, 0)
	cb.Transaction = nil

	priority := svc.CalculatePriority(cb)
	if priority < 0 {
		t.Errorf("CalculatePriority(nil tx) = %.1f, must be >= 0", priority)
	}
}

func TestScoringService_CalculatePriority_UrgencyDominatesWhenDeadlineClose(t *testing.T) {
	svc := service.NewScoringService()

	urgent := makeCB(domain.ReasonCodeUnrecognized, 0, domain.Evidence{}, 50)   // very close deadline
	comfortable := makeCB(domain.ReasonCodeUnrecognized, 10, domain.Evidence{}, 50) // far deadline

	pUrgent := svc.CalculatePriority(urgent)
	pComfortable := svc.CalculatePriority(comfortable)

	if pUrgent <= pComfortable {
		t.Errorf("Urgent deadline should raise priority: urgent=%.1f, comfortable=%.1f", pUrgent, pComfortable)
	}
}
