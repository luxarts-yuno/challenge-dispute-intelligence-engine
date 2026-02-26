package service_test

import (
	"testing"
	"time"

	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/domain"
	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/repository"
	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/service"
)

func buildAnalysisService() (service.AnalysisService, repository.ChargebackRepository, repository.TransactionRepository) {
	txRepo := repository.NewTransactionRepository()
	cbRepo := repository.NewChargebackRepository()
	scoringSvc := service.NewScoringService()
	svc := service.NewAnalysisService(cbRepo, txRepo, scoringSvc)
	return svc, cbRepo, txRepo
}

func TestAnalysisService_GetAnalysis_Empty(t *testing.T) {
	svc, _, _ := buildAnalysisService()

	result, err := svc.GetAnalysis()
	if err != nil {
		t.Fatalf("GetAnalysis() error = %v", err)
	}
	if result.TotalChargebacks != 0 {
		t.Errorf("GetAnalysis() TotalChargebacks = %d, want 0", result.TotalChargebacks)
	}
}

func TestAnalysisService_GetAnalysis_TotalChargebacks(t *testing.T) {
	svc, cbRepo, txRepo := buildAnalysisService()

	for i := 0; i < 3; i++ {
		txID := "TXN-" + string(rune('A'+i))
		cbID := "CB-" + string(rune('A'+i))
		_ = txRepo.Save(buildTx(txID, 100.0, domain.CountryBrazil))
		_ = cbRepo.Save(buildCB(cbID, txID, domain.ReasonCodeFraud, 5))
	}

	result, err := svc.GetAnalysis()
	if err != nil {
		t.Fatalf("GetAnalysis() error = %v", err)
	}
	if result.TotalChargebacks != 3 {
		t.Errorf("GetAnalysis() TotalChargebacks = %d, want 3", result.TotalChargebacks)
	}
}

func TestAnalysisService_GetAnalysis_ReasonCodeDistribution(t *testing.T) {
	svc, cbRepo, txRepo := buildAnalysisService()

	_ = txRepo.Save(buildTx("TXN-1", 100.0, domain.CountryBrazil))
	_ = txRepo.Save(buildTx("TXN-2", 100.0, domain.CountryBrazil))
	_ = txRepo.Save(buildTx("TXN-3", 100.0, domain.CountryBrazil))

	_ = cbRepo.Save(buildCB("CB-1", "TXN-1", domain.ReasonCodeFraud, 5))
	_ = cbRepo.Save(buildCB("CB-2", "TXN-2", domain.ReasonCodeFraud, 5))
	_ = cbRepo.Save(buildCB("CB-3", "TXN-3", domain.ReasonCodeNotReceived, 5))

	result, err := svc.GetAnalysis()
	if err != nil {
		t.Fatalf("GetAnalysis() error = %v", err)
	}

	if len(result.ReasonCodeStats) == 0 {
		t.Fatal("GetAnalysis() ReasonCodeStats is empty")
	}
	// Fraud should be first (most common)
	if result.ReasonCodeStats[0].ReasonCode != domain.ReasonCodeFraud {
		t.Errorf("GetAnalysis() first reason code = %v, want F", result.ReasonCodeStats[0].ReasonCode)
	}
	if result.ReasonCodeStats[0].Count != 2 {
		t.Errorf("GetAnalysis() Fraud count = %d, want 2", result.ReasonCodeStats[0].Count)
	}
}

func TestAnalysisService_GetAnalysis_AverageWinnability(t *testing.T) {
	svc, cbRepo, txRepo := buildAnalysisService()

	_ = txRepo.Save(buildTx("TXN-1", 100.0, domain.CountryBrazil))
	_ = cbRepo.Save(buildCB("CB-1", "TXN-1", domain.ReasonCodeDuplicate, 8))

	result, err := svc.GetAnalysis()
	if err != nil {
		t.Fatalf("GetAnalysis() error = %v", err)
	}
	if result.AverageWinnability <= 0 {
		t.Errorf("GetAnalysis() AverageWinnability = %.1f, want > 0", result.AverageWinnability)
	}
}

func TestAnalysisService_GetAnalysis_TotalAmountAtRisk(t *testing.T) {
	svc, cbRepo, txRepo := buildAnalysisService()

	_ = txRepo.Save(buildTx("TXN-1", 300.0, domain.CountryBrazil))
	_ = txRepo.Save(buildTx("TXN-2", 500.0, domain.CountryColombia))
	_ = cbRepo.Save(buildCB("CB-1", "TXN-1", domain.ReasonCodeFraud, 5))
	_ = cbRepo.Save(buildCB("CB-2", "TXN-2", domain.ReasonCodeFraud, 5))

	result, err := svc.GetAnalysis()
	if err != nil {
		t.Fatalf("GetAnalysis() error = %v", err)
	}
	if result.TotalAmountAtRisk != 800.0 {
		t.Errorf("GetAnalysis() TotalAmountAtRisk = %.2f, want 800.00", result.TotalAmountAtRisk)
	}
}

func TestAnalysisService_GetAnalysis_CountryStats(t *testing.T) {
	svc, cbRepo, txRepo := buildAnalysisService()

	txBR1 := buildTx("TXN-1", 100.0, domain.CountryBrazil)
	txBR2 := buildTx("TXN-2", 100.0, domain.CountryBrazil)
	txMX := buildTx("TXN-3", 100.0, domain.CountryMexico)
	_ = txRepo.Save(txBR1)
	_ = txRepo.Save(txBR2)
	_ = txRepo.Save(txMX)

	cb1 := buildCB("CB-1", "TXN-1", domain.ReasonCodeFraud, 5)
	cb2 := buildCB("CB-2", "TXN-2", domain.ReasonCodeFraud, 5)
	cb3 := buildCB("CB-3", "TXN-3", domain.ReasonCodeFraud, 5)
	_ = cbRepo.Save(cb1)
	_ = cbRepo.Save(cb2)
	_ = cbRepo.Save(cb3)

	result, err := svc.GetAnalysis()
	if err != nil {
		t.Fatalf("GetAnalysis() error = %v", err)
	}
	if len(result.CountryStats) == 0 {
		t.Fatal("GetAnalysis() CountryStats is empty")
	}
}

func TestAnalysisService_GetAnalysis_TimePatterns(t *testing.T) {
	svc, cbRepo, txRepo := buildAnalysisService()

	tx := buildTx("TXN-1", 100.0, domain.CountryBrazil)
	tx.Timestamp = time.Now().AddDate(0, 0, -35) // 35 days ago
	_ = txRepo.Save(tx)

	cb := buildCB("CB-1", "TXN-1", domain.ReasonCodeFraud, 5)
	cb.DisputeDate = time.Now() // 35 days after purchase → bucket 45
	_ = cbRepo.Save(cb)

	result, err := svc.GetAnalysis()
	if err != nil {
		t.Fatalf("GetAnalysis() error = %v", err)
	}
	if len(result.TimePatterns) == 0 {
		t.Error("GetAnalysis() TimePatterns is empty")
	}
}

func TestAnalysisService_GetAnalysis_ChargebackWithoutTransaction(t *testing.T) {
	svc, cbRepo, _ := buildAnalysisService()

	// Chargeback with no matching transaction in repo
	_ = cbRepo.Save(buildCB("CB-1", "TXN-MISSING", domain.ReasonCodeFraud, 5))

	result, err := svc.GetAnalysis()
	if err != nil {
		t.Fatalf("GetAnalysis() error = %v", err)
	}
	if result.TotalChargebacks != 1 {
		t.Errorf("GetAnalysis() TotalChargebacks = %d, want 1", result.TotalChargebacks)
	}
}
