package service_test

import (
	"testing"
	"time"

	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/domain"
	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/repository"
	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/service"
)

func buildFraudService() (service.FraudService, repository.ChargebackRepository, repository.TransactionRepository) {
	txRepo := repository.NewTransactionRepository()
	cbRepo := repository.NewChargebackRepository()
	svc := service.NewFraudService(cbRepo, txRepo)
	return svc, cbRepo, txRepo
}

func TestFraudService_DetectPatterns_Empty(t *testing.T) {
	svc, _, _ := buildFraudService()

	result, err := svc.DetectPatterns()
	if err != nil {
		t.Fatalf("DetectPatterns() error = %v", err)
	}
	if result.Total != 0 {
		t.Errorf("DetectPatterns() Total = %d, want 0", result.Total)
	}
}

func TestFraudService_DetectPatterns_NoFraud(t *testing.T) {
	svc, cbRepo, txRepo := buildFraudService()

	// One chargeback per customer — no cluster
	for i := 0; i < 3; i++ {
		txID := "TXN-" + string(rune('A'+i))
		cbID := "CB-" + string(rune('A'+i))
		custID := "CUST-" + string(rune('A'+i))
		tx := buildTx(txID, 100.0, domain.CountryBrazil)
		tx.CustomerID = custID
		_ = txRepo.Save(tx)
		cb := buildCB(cbID, txID, domain.ReasonCodeFraud, 5)
		cb.Transaction = tx
		_ = cbRepo.Save(cb)
	}

	result, err := svc.DetectPatterns()
	if err != nil {
		t.Fatalf("DetectPatterns() error = %v", err)
	}
	if result.Total != 0 {
		t.Errorf("DetectPatterns() Total = %d, want 0 (no patterns)", result.Total)
	}
}

func TestFraudService_DetectPatterns_RepeatedCustomer(t *testing.T) {
	svc, cbRepo, txRepo := buildFraudService()

	// Same customer, 3 disputes within 10 days
	custID := "CUST-FRAUD"
	now := time.Now()
	for i := 0; i < 3; i++ {
		txID := "TXN-" + string(rune('A'+i))
		cbID := "CB-" + string(rune('A'+i))
		tx := buildTx(txID, 200.0, domain.CountryBrazil)
		tx.CustomerID = custID
		_ = txRepo.Save(tx)

		cb := buildCB(cbID, txID, domain.ReasonCodeFraud, 5)
		cb.DisputeDate = now.Add(time.Duration(i) * 24 * time.Hour)
		cb.Transaction = tx
		_ = cbRepo.Save(cb)
	}

	result, err := svc.DetectPatterns()
	if err != nil {
		t.Fatalf("DetectPatterns() error = %v", err)
	}
	if result.Total == 0 {
		t.Error("DetectPatterns() should detect repeated customer pattern")
	}

	found := false
	for _, p := range result.Patterns {
		if p.PatternType == "repeated_customer" {
			found = true
			break
		}
	}
	if !found {
		t.Error("DetectPatterns() should have a 'repeated_customer' pattern")
	}
}

func TestFraudService_DetectPatterns_CategorySpike(t *testing.T) {
	svc, cbRepo, txRepo := buildFraudService()

	// 5 different customers, same category, within 10 days
	now := time.Now()
	for i := 0; i < 5; i++ {
		txID := "TXN-" + string(rune('A'+i))
		cbID := "CB-" + string(rune('A'+i))
		custID := "CUST-" + string(rune('A'+i))

		tx := buildTx(txID, 150.0, domain.CountryColombia)
		tx.CustomerID = custID
		tx.Category = domain.CategoryElectronics
		_ = txRepo.Save(tx)

		cb := buildCB(cbID, txID, domain.ReasonCodeNotAsDescribed, 5)
		cb.DisputeDate = now.Add(time.Duration(i) * 24 * time.Hour)
		cb.Transaction = tx
		_ = cbRepo.Save(cb)
	}

	result, err := svc.DetectPatterns()
	if err != nil {
		t.Fatalf("DetectPatterns() error = %v", err)
	}

	found := false
	for _, p := range result.Patterns {
		if p.PatternType == "category_spike" {
			found = true
			break
		}
	}
	if !found {
		t.Error("DetectPatterns() should detect category_spike pattern")
	}
}

func TestFraudService_DetectPatterns_ChargebackWithoutTransaction(t *testing.T) {
	svc, cbRepo, _ := buildFraudService()

	// Chargebacks with no associated transaction — should not panic
	for i := 0; i < 4; i++ {
		cb := buildCB("CB-"+string(rune('A'+i)), "TXN-MISSING", domain.ReasonCodeFraud, 5)
		cb.Transaction = nil
		_ = cbRepo.Save(cb)
	}

	_, err := svc.DetectPatterns()
	if err != nil {
		t.Fatalf("DetectPatterns() with nil transactions error = %v", err)
	}
}
