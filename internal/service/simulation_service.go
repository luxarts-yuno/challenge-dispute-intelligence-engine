package service

import (
	"math"

	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/repository"
)

const chargebackFee = 50.0 // average fee per chargeback in USD

type SimulationRequest struct {
	Strategy  string  `json:"strategy" binding:"required"` // fight_above | refund_below
	Threshold float64 `json:"threshold"`                   // winnability % for fight_above
	Amount    float64 `json:"amount"`                      // USD limit for refund_below
}

type SimulationResult struct {
	Strategy               string  `json:"strategy"`
	ChargebacksAffected    int     `json:"chargebacks_affected"`
	ProjectedRecoveryUSD   float64 `json:"projected_recovery_usd"`
	FeesSavedUSD           float64 `json:"fees_saved_usd"`
	TotalBenefitUSD        float64 `json:"total_benefit_usd"`
	EstimatedWinRate       float64 `json:"estimated_win_rate_percent"`
}

type SimulationService interface {
	Simulate(req SimulationRequest) (*SimulationResult, error)
}

type simulationService struct {
	chargebackRepo  repository.ChargebackRepository
	transactionRepo repository.TransactionRepository
	scoring         ScoringService
}

func NewSimulationService(
	cbRepo repository.ChargebackRepository,
	txRepo repository.TransactionRepository,
	scoring ScoringService,
) SimulationService {
	return &simulationService{
		chargebackRepo:  cbRepo,
		transactionRepo: txRepo,
		scoring:         scoring,
	}
}

func (s *simulationService) Simulate(req SimulationRequest) (*SimulationResult, error) {
	chargebacks, err := s.chargebackRepo.GetAll()
	if err != nil {
		return nil, err
	}

	for _, cb := range chargebacks {
		tx, _ := s.transactionRepo.GetByID(cb.TransactionID)
		cb.Transaction = tx
		cb.WinnabilityScore = s.scoring.CalculateWinnability(cb)
	}

	var affected int
	var projectedRecovery, totalWinnability float64

	switch req.Strategy {
	case "fight_above":
		for _, cb := range chargebacks {
			if cb.WinnabilityScore >= req.Threshold {
				affected++
				totalWinnability += cb.WinnabilityScore
				if cb.Transaction != nil {
					// Expected recovery = amount * (winnability / 100)
					projectedRecovery += cb.Transaction.Amount * (cb.WinnabilityScore / 100)
				}
			}
		}
	case "refund_below":
		for _, cb := range chargebacks {
			if cb.Transaction != nil && cb.Transaction.Amount <= req.Amount {
				affected++
				totalWinnability += cb.WinnabilityScore
				// Refunding proactively avoids the chargeback fee
				projectedRecovery += 0 // no revenue recovered, but fee is saved
			}
		}
	}

	var avgWinRate float64
	if affected > 0 {
		avgWinRate = math.Round(totalWinnability/float64(affected)*100) / 100
	}

	feesSaved := float64(affected) * chargebackFee
	totalBenefit := math.Round((projectedRecovery+feesSaved)*100) / 100
	projectedRecovery = math.Round(projectedRecovery*100) / 100

	return &SimulationResult{
		Strategy:             req.Strategy,
		ChargebacksAffected:  affected,
		ProjectedRecoveryUSD: projectedRecovery,
		FeesSavedUSD:         feesSaved,
		TotalBenefitUSD:      totalBenefit,
		EstimatedWinRate:     avgWinRate,
	}, nil
}
