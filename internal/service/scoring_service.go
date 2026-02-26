package service

import (
	"math"
	"time"

	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/domain"
)

// baseScores reflects the structural winnability of each reason code.
var baseScores = map[domain.ReasonCode]float64{
	domain.ReasonCodeDuplicate:          75,
	domain.ReasonCodeNotReceived:        70,
	domain.ReasonCodeCreditNotProcessed: 65,
	domain.ReasonCodeNotAsDescribed:     55,
	domain.ReasonCodeFraud:              40,
	domain.ReasonCodeUnrecognized:       35,
}

type ScoringService interface {
	CalculateWinnability(cb *domain.Chargeback) float64
	CalculatePriority(cb *domain.Chargeback) float64
}

type scoringService struct{}

func NewScoringService() ScoringService {
	return &scoringService{}
}

// CalculateWinnability returns a score 0–100 estimating the probability of winning the dispute.
func (s *scoringService) CalculateWinnability(cb *domain.Chargeback) float64 {
	score := baseScores[cb.ReasonCode]

	// Evidence bonuses
	ev := cb.Evidence
	if ev.DeliveryConfirmation {
		score += 15
	}
	if ev.ThreeDSAuth {
		score += 20
	}
	if ev.TrackingNumber != "" {
		score += 12
	}
	if ev.CustomerServiceNotes {
		score += 10
	}
	if ev.ProductPhotos {
		score += 10
	}
	if ev.RefundTransactionID != "" {
		score += 20
	}

	// Transaction amount bonus
	if cb.Transaction != nil {
		switch {
		case cb.Transaction.Amount >= 1000:
			score += 10
		case cb.Transaction.Amount >= 500:
			score += 5
		}
	}

	// Deadline pressure: very little time left means less thorough response possible
	daysLeft := time.Until(cb.DeadlineDate).Hours() / 24
	switch {
	case daysLeft < 1:
		score -= 20
	case daysLeft < 2:
		score -= 10
	case daysLeft > 7:
		score += 5
	}

	return math.Min(math.Max(score, 0), 100)
}

// CalculatePriority returns a composite score for queue ordering.
// Weights: winnability 40%, financial impact 30%, urgency 30%.
func (s *scoringService) CalculatePriority(cb *domain.Chargeback) float64 {
	winnability := s.CalculateWinnability(cb)

	var financialScore float64
	if cb.Transaction != nil {
		financialScore = math.Min(cb.Transaction.Amount/2000*100, 100)
	}

	daysLeft := time.Until(cb.DeadlineDate).Hours() / 24
	urgencyScore := math.Max((10-daysLeft)/10*100, 0)
	urgencyScore = math.Min(urgencyScore, 100)

	return (winnability * 0.4) + (financialScore * 0.3) + (urgencyScore * 0.3)
}
