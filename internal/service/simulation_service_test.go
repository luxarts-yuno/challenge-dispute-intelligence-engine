package service_test

import (
	"testing"

	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/domain"
	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/repository"
	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/service"
)

func buildSimulationService() (service.SimulationService, repository.ChargebackRepository, repository.TransactionRepository) {
	txRepo := repository.NewTransactionRepository()
	cbRepo := repository.NewChargebackRepository()
	scoringSvc := service.NewScoringService()
	svc := service.NewSimulationService(cbRepo, txRepo, scoringSvc)
	return svc, cbRepo, txRepo
}

func TestSimulationService_Simulate_FightAbove_MatchingChargebacks(t *testing.T) {
	svc, cbRepo, txRepo := buildSimulationService()

	// High winnability CB
	tx := buildTx("TXN-001", 500.0, domain.CountryBrazil)
	_ = txRepo.Save(tx)
	cb := buildCB("CB-001", "TXN-001", domain.ReasonCodeDuplicate, 8)
	cb.Evidence = domain.Evidence{DeliveryConfirmation: true, ThreeDSAuth: true}
	_ = cbRepo.Save(cb)

	result, err := svc.Simulate(service.SimulationRequest{Strategy: "fight_above", Threshold: 50})
	if err != nil {
		t.Fatalf("Simulate() error = %v", err)
	}
	if result.ChargebacksAffected == 0 {
		t.Error("Simulate(fight_above, 50) should match at least 1 chargeback")
	}
	if result.ProjectedRecoveryUSD <= 0 {
		t.Error("Simulate(fight_above) ProjectedRecoveryUSD should be > 0")
	}
	if result.FeesSavedUSD <= 0 {
		t.Error("Simulate(fight_above) FeesSavedUSD should be > 0")
	}
}

func TestSimulationService_Simulate_FightAbove_NoMatchAboveThreshold(t *testing.T) {
	svc, cbRepo, txRepo := buildSimulationService()

	// Low winnability CB
	tx := buildTx("TXN-001", 20.0, domain.CountryBrazil)
	_ = txRepo.Save(tx)
	cb := buildCB("CB-001", "TXN-001", domain.ReasonCodeUnrecognized, 1)
	cb.Evidence = domain.Evidence{}
	_ = cbRepo.Save(cb)

	result, err := svc.Simulate(service.SimulationRequest{Strategy: "fight_above", Threshold: 99})
	if err != nil {
		t.Fatalf("Simulate() error = %v", err)
	}
	if result.ChargebacksAffected != 0 {
		t.Errorf("Simulate(fight_above, 99) ChargebacksAffected = %d, want 0", result.ChargebacksAffected)
	}
}

func TestSimulationService_Simulate_RefundBelow_MatchingChargebacks(t *testing.T) {
	svc, cbRepo, txRepo := buildSimulationService()

	// Small amount CB
	tx := buildTx("TXN-001", 30.0, domain.CountryMexico)
	_ = txRepo.Save(tx)
	_ = cbRepo.Save(buildCB("CB-001", "TXN-001", domain.ReasonCodeFraud, 5))

	// Large amount CB — should NOT be included
	tx2 := buildTx("TXN-002", 500.0, domain.CountryMexico)
	_ = txRepo.Save(tx2)
	_ = cbRepo.Save(buildCB("CB-002", "TXN-002", domain.ReasonCodeFraud, 5))

	result, err := svc.Simulate(service.SimulationRequest{Strategy: "refund_below", Amount: 50})
	if err != nil {
		t.Fatalf("Simulate() error = %v", err)
	}
	if result.ChargebacksAffected != 1 {
		t.Errorf("Simulate(refund_below, 50) ChargebacksAffected = %d, want 1", result.ChargebacksAffected)
	}
	// Refund strategy recovers no revenue directly, only saves fees
	if result.FeesSavedUSD <= 0 {
		t.Error("Simulate(refund_below) FeesSavedUSD should be > 0")
	}
}

func TestSimulationService_Simulate_Empty(t *testing.T) {
	svc, _, _ := buildSimulationService()

	result, err := svc.Simulate(service.SimulationRequest{Strategy: "fight_above", Threshold: 70})
	if err != nil {
		t.Fatalf("Simulate() error = %v", err)
	}
	if result.ChargebacksAffected != 0 {
		t.Errorf("Simulate(empty) ChargebacksAffected = %d, want 0", result.ChargebacksAffected)
	}
}

func TestSimulationService_Simulate_WinRateIsZeroWhenNoChargebacks(t *testing.T) {
	svc, _, _ := buildSimulationService()

	result, err := svc.Simulate(service.SimulationRequest{Strategy: "fight_above", Threshold: 70})
	if err != nil {
		t.Fatalf("Simulate() error = %v", err)
	}
	if result.EstimatedWinRate != 0 {
		t.Errorf("Simulate(empty) EstimatedWinRate = %.1f, want 0", result.EstimatedWinRate)
	}
}

func TestSimulationService_Simulate_TotalBenefitIsSum(t *testing.T) {
	svc, cbRepo, txRepo := buildSimulationService()

	tx := buildTx("TXN-001", 800.0, domain.CountryBrazil)
	_ = txRepo.Save(tx)
	cb := buildCB("CB-001", "TXN-001", domain.ReasonCodeDuplicate, 8)
	cb.Evidence = domain.Evidence{DeliveryConfirmation: true}
	_ = cbRepo.Save(cb)

	result, err := svc.Simulate(service.SimulationRequest{Strategy: "fight_above", Threshold: 50})
	if err != nil {
		t.Fatalf("Simulate() error = %v", err)
	}

	expected := result.ProjectedRecoveryUSD + result.FeesSavedUSD
	// Allow floating point rounding
	diff := result.TotalBenefitUSD - expected
	if diff > 0.01 || diff < -0.01 {
		t.Errorf("TotalBenefitUSD = %.2f, want %.2f (recovery + fees)", result.TotalBenefitUSD, expected)
	}
}
