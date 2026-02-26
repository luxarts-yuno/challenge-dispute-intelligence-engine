package service_test

import (
	"testing"
	"time"

	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/domain"
	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/repository"
	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/service"
)

// helpers shared across service tests
func buildTx(id string, amount float64, country domain.Country) *domain.Transaction {
	return &domain.Transaction{
		TransactionID:  id,
		CustomerID:     "CUST-001",
		Amount:         amount,
		Currency:       domain.CurrencyBRL,
		Country:        country,
		Category:       domain.CategoryElectronics,
		Timestamp:      time.Now().AddDate(0, 0, -30),
		DeliveryStatus: domain.DeliveryStatusDelivered,
	}
}

func buildCB(id, txID string, rc domain.ReasonCode, daysLeft int) *domain.Chargeback {
	return &domain.Chargeback{
		ChargebackID:  id,
		TransactionID: txID,
		ReasonCode:    rc,
		DisputeDate:   time.Now().AddDate(0, 0, -2),
		DeadlineDate:  time.Now().Add(time.Duration(daysLeft) * 24 * time.Hour),
		Evidence:      domain.Evidence{DeliveryConfirmation: true},
	}
}

func buildChargebackService() (service.ChargebackService, repository.ChargebackRepository, repository.TransactionRepository) {
	txRepo := repository.NewTransactionRepository()
	cbRepo := repository.NewChargebackRepository()
	scoringSvc := service.NewScoringService()
	evidenceSvc := service.NewEvidenceService()
	svc := service.NewChargebackService(cbRepo, txRepo, scoringSvc, evidenceSvc)
	return svc, cbRepo, txRepo
}

func TestChargebackService_List_DefaultPagination(t *testing.T) {
	svc, cbRepo, txRepo := buildChargebackService()

	tx := buildTx("TXN-001", 200.0, domain.CountryBrazil)
	_ = txRepo.Save(tx)
	_ = cbRepo.Save(buildCB("CB-001", "TXN-001", domain.ReasonCodeFraud, 5))

	result, err := svc.List(service.ChargebackListParams{Page: 1, Limit: 20})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(result.Data) != 1 {
		t.Errorf("List() len = %d, want 1", len(result.Data))
	}
	if result.Total != 1 {
		t.Errorf("List() Total = %d, want 1", result.Total)
	}
}

func TestChargebackService_List_FilterByReasonCode(t *testing.T) {
	svc, cbRepo, txRepo := buildChargebackService()

	_ = txRepo.Save(buildTx("TXN-001", 100.0, domain.CountryBrazil))
	_ = txRepo.Save(buildTx("TXN-002", 200.0, domain.CountryBrazil))
	_ = cbRepo.Save(buildCB("CB-001", "TXN-001", domain.ReasonCodeFraud, 5))
	_ = cbRepo.Save(buildCB("CB-002", "TXN-002", domain.ReasonCodeNotReceived, 5))

	rc := domain.ReasonCodeFraud
	result, err := svc.List(service.ChargebackListParams{
		Filters: repository.ChargebackFilters{ReasonCode: &rc},
		Page:    1, Limit: 20,
	})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(result.Data) != 1 {
		t.Errorf("List(F) len = %d, want 1", len(result.Data))
	}
	if result.Data[0].ReasonCode != domain.ReasonCodeFraud {
		t.Errorf("List(F) reason code = %v, want F", result.Data[0].ReasonCode)
	}
}

func TestChargebackService_List_FilterByCountry(t *testing.T) {
	svc, cbRepo, txRepo := buildChargebackService()

	txBR := buildTx("TXN-001", 100.0, domain.CountryBrazil)
	txMX := buildTx("TXN-002", 200.0, domain.CountryMexico)
	_ = txRepo.Save(txBR)
	_ = txRepo.Save(txMX)

	cb1 := buildCB("CB-001", "TXN-001", domain.ReasonCodeFraud, 5)
	cb1.Transaction = txBR
	cb2 := buildCB("CB-002", "TXN-002", domain.ReasonCodeFraud, 5)
	cb2.Transaction = txMX
	_ = cbRepo.Save(cb1)
	_ = cbRepo.Save(cb2)

	country := domain.CountryBrazil
	result, err := svc.List(service.ChargebackListParams{
		Filters: repository.ChargebackFilters{Country: &country},
		Page:    1, Limit: 20,
	})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(result.Data) != 1 {
		t.Errorf("List(BR) len = %d, want 1", len(result.Data))
	}
}

func TestChargebackService_List_SortByWinnability(t *testing.T) {
	svc, cbRepo, txRepo := buildChargebackService()

	_ = txRepo.Save(buildTx("TXN-001", 100.0, domain.CountryBrazil))
	_ = txRepo.Save(buildTx("TXN-002", 100.0, domain.CountryBrazil))

	cbLow := buildCB("CB-001", "TXN-001", domain.ReasonCodeUnrecognized, 5)
	cbLow.Evidence = domain.Evidence{}
	cbHigh := buildCB("CB-002", "TXN-002", domain.ReasonCodeDuplicate, 8)
	cbHigh.Evidence = domain.Evidence{DeliveryConfirmation: true}

	_ = cbRepo.Save(cbLow)
	_ = cbRepo.Save(cbHigh)

	result, err := svc.List(service.ChargebackListParams{SortBy: "winnability", Page: 1, Limit: 20})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(result.Data) < 2 {
		t.Fatalf("expected at least 2 results")
	}
	if result.Data[0].WinnabilityScore < result.Data[1].WinnabilityScore {
		t.Errorf("List(winnability) not sorted: first=%.1f < second=%.1f", result.Data[0].WinnabilityScore, result.Data[1].WinnabilityScore)
	}
}

func TestChargebackService_List_SortByAmount(t *testing.T) {
	svc, cbRepo, txRepo := buildChargebackService()

	_ = txRepo.Save(buildTx("TXN-001", 50.0, domain.CountryBrazil))
	_ = txRepo.Save(buildTx("TXN-002", 1500.0, domain.CountryBrazil))
	_ = cbRepo.Save(buildCB("CB-001", "TXN-001", domain.ReasonCodeFraud, 5))
	_ = cbRepo.Save(buildCB("CB-002", "TXN-002", domain.ReasonCodeFraud, 5))

	result, err := svc.List(service.ChargebackListParams{SortBy: "amount", Page: 1, Limit: 20})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(result.Data) < 2 {
		t.Fatalf("expected at least 2 results")
	}
	if result.Data[0].Transaction.Amount < result.Data[1].Transaction.Amount {
		t.Errorf("List(amount) not sorted: first=%.1f < second=%.1f", result.Data[0].Transaction.Amount, result.Data[1].Transaction.Amount)
	}
}

func TestChargebackService_List_SortByDeadline(t *testing.T) {
	svc, cbRepo, txRepo := buildChargebackService()

	_ = txRepo.Save(buildTx("TXN-001", 100.0, domain.CountryBrazil))
	_ = txRepo.Save(buildTx("TXN-002", 100.0, domain.CountryBrazil))
	_ = cbRepo.Save(buildCB("CB-001", "TXN-001", domain.ReasonCodeFraud, 8))
	_ = cbRepo.Save(buildCB("CB-002", "TXN-002", domain.ReasonCodeFraud, 2))

	result, err := svc.List(service.ChargebackListParams{SortBy: "deadline", Page: 1, Limit: 20})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(result.Data) < 2 {
		t.Fatalf("expected at least 2 results")
	}
	if !result.Data[0].DeadlineDate.Before(result.Data[1].DeadlineDate) {
		t.Errorf("List(deadline) not sorted by earliest first")
	}
}

func TestChargebackService_List_Pagination(t *testing.T) {
	svc, cbRepo, txRepo := buildChargebackService()

	for i := 0; i < 5; i++ {
		txID := "TXN-" + string(rune('A'+i))
		cbID := "CB-" + string(rune('A'+i))
		_ = txRepo.Save(buildTx(txID, 100.0, domain.CountryBrazil))
		_ = cbRepo.Save(buildCB(cbID, txID, domain.ReasonCodeFraud, 5))
	}

	p1, _ := svc.List(service.ChargebackListParams{Page: 1, Limit: 2})
	p2, _ := svc.List(service.ChargebackListParams{Page: 2, Limit: 2})
	p3, _ := svc.List(service.ChargebackListParams{Page: 3, Limit: 2})

	if len(p1.Data) != 2 {
		t.Errorf("page 1 len = %d, want 2", len(p1.Data))
	}
	if len(p2.Data) != 2 {
		t.Errorf("page 2 len = %d, want 2", len(p2.Data))
	}
	if len(p3.Data) != 1 {
		t.Errorf("page 3 len = %d, want 1", len(p3.Data))
	}
	if p1.Total != 5 {
		t.Errorf("Total = %d, want 5", p1.Total)
	}
	if p1.TotalPages != 3 {
		t.Errorf("TotalPages = %d, want 3", p1.TotalPages)
	}
}

func TestChargebackService_List_PageBeyondTotal(t *testing.T) {
	svc, cbRepo, txRepo := buildChargebackService()
	_ = txRepo.Save(buildTx("TXN-001", 100.0, domain.CountryBrazil))
	_ = cbRepo.Save(buildCB("CB-001", "TXN-001", domain.ReasonCodeFraud, 5))

	result, err := svc.List(service.ChargebackListParams{Page: 999, Limit: 20})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(result.Data) != 0 {
		t.Errorf("List(page beyond total) len = %d, want 0", len(result.Data))
	}
}

func TestChargebackService_List_ScoresComputed(t *testing.T) {
	svc, cbRepo, txRepo := buildChargebackService()
	_ = txRepo.Save(buildTx("TXN-001", 300.0, domain.CountryBrazil))
	_ = cbRepo.Save(buildCB("CB-001", "TXN-001", domain.ReasonCodeNotReceived, 5))

	result, _ := svc.List(service.ChargebackListParams{Page: 1, Limit: 20})
	if result.Data[0].WinnabilityScore == 0 {
		t.Error("List() should compute WinnabilityScore")
	}
	if result.Data[0].PriorityScore == 0 {
		t.Error("List() should compute PriorityScore")
	}
}

func TestChargebackService_GetDetail_Found(t *testing.T) {
	svc, cbRepo, txRepo := buildChargebackService()
	_ = txRepo.Save(buildTx("TXN-001", 200.0, domain.CountryBrazil))
	_ = cbRepo.Save(buildCB("CB-001", "TXN-001", domain.ReasonCodeFraud, 5))

	detail, err := svc.GetDetail("CB-001")
	if err != nil {
		t.Fatalf("GetDetail() error = %v", err)
	}
	if detail.Chargeback.ChargebackID != "CB-001" {
		t.Errorf("GetDetail() ChargebackID = %v, want CB-001", detail.Chargeback.ChargebackID)
	}
	if len(detail.EvidenceRecommendations) == 0 {
		t.Error("GetDetail() should include evidence recommendations")
	}
}

func TestChargebackService_GetDetail_NotFound(t *testing.T) {
	svc, _, _ := buildChargebackService()

	_, err := svc.GetDetail("NONEXISTENT")
	if err == nil {
		t.Error("GetDetail() expected error for nonexistent ID, got nil")
	}
}
