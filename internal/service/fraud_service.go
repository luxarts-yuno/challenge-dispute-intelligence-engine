package service

import (
	"time"

	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/domain"
	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/repository"
)

type FraudPattern struct {
	PatternType string               `json:"pattern_type"`
	Description string               `json:"description"`
	Severity    string               `json:"severity"` // high, medium, low
	Chargebacks []*domain.Chargeback `json:"chargebacks"`
}

type FraudPatternsResult struct {
	Patterns []FraudPattern `json:"patterns"`
	Total    int            `json:"total_patterns_found"`
}

type FraudService interface {
	DetectPatterns() (*FraudPatternsResult, error)
}

type fraudService struct {
	chargebackRepo  repository.ChargebackRepository
	transactionRepo repository.TransactionRepository
}

func NewFraudService(
	cbRepo repository.ChargebackRepository,
	txRepo repository.TransactionRepository,
) FraudService {
	return &fraudService{
		chargebackRepo:  cbRepo,
		transactionRepo: txRepo,
	}
}

func (s *fraudService) DetectPatterns() (*FraudPatternsResult, error) {
	chargebacks, err := s.chargebackRepo.GetAll()
	if err != nil {
		return nil, err
	}

	// Enrich with transactions
	for _, cb := range chargebacks {
		tx, _ := s.transactionRepo.GetByID(cb.TransactionID)
		cb.Transaction = tx
	}

	patterns := make([]FraudPattern, 0)

	patterns = append(patterns, s.detectRepeatedCustomer(chargebacks)...)
	patterns = append(patterns, s.detectRepeatedCategory(chargebacks)...)

	return &FraudPatternsResult{
		Patterns: patterns,
		Total:    len(patterns),
	}, nil
}

// detectRepeatedCustomer flags customers with 3+ disputes within 30 days.
func (s *fraudService) detectRepeatedCustomer(chargebacks []*domain.Chargeback) []FraudPattern {
	byCustomer := make(map[string][]*domain.Chargeback)
	for _, cb := range chargebacks {
		if cb.Transaction == nil {
			continue
		}
		byCustomer[cb.Transaction.CustomerID] = append(byCustomer[cb.Transaction.CustomerID], cb)
	}

	var patterns []FraudPattern
	for customerID, cbs := range byCustomer {
		clusters := findTimeClusters(cbs, 30*24*time.Hour, 3)
		for _, cluster := range clusters {
			patterns = append(patterns, FraudPattern{
				PatternType: "repeated_customer",
				Description: "Customer " + customerID + " has " + itoa(len(cluster)) + " disputes within a 30-day window",
				Severity:    "high",
				Chargebacks: cluster,
			})
		}
	}
	return patterns
}

// detectRepeatedCategory flags categories with 5+ disputes from different customers within 14 days.
func (s *fraudService) detectRepeatedCategory(chargebacks []*domain.Chargeback) []FraudPattern {
	byCategory := make(map[domain.Category][]*domain.Chargeback)
	for _, cb := range chargebacks {
		if cb.Transaction == nil {
			continue
		}
		byCategory[cb.Transaction.Category] = append(byCategory[cb.Transaction.Category], cb)
	}

	var patterns []FraudPattern
	for category, cbs := range byCategory {
		clusters := findTimeClusters(cbs, 14*24*time.Hour, 5)
		for _, cluster := range clusters {
			// Verify it involves different customers
			customers := make(map[string]struct{})
			for _, cb := range cluster {
				if cb.Transaction != nil {
					customers[cb.Transaction.CustomerID] = struct{}{}
				}
			}
			if len(customers) >= 3 {
				patterns = append(patterns, FraudPattern{
					PatternType: "category_spike",
					Description: "Category '" + string(category) + "' has " + itoa(len(cluster)) + " disputes from " + itoa(len(customers)) + " different customers within 14 days",
					Severity:    "medium",
					Chargebacks: cluster,
				})
			}
		}
	}
	return patterns
}

// findTimeClusters groups chargebacks where at least minCount fall within window duration of each other.
func findTimeClusters(cbs []*domain.Chargeback, window time.Duration, minCount int) [][]*domain.Chargeback {
	if len(cbs) < minCount {
		return nil
	}

	var clusters [][]*domain.Chargeback
	used := make(map[int]bool)

	for i, cb := range cbs {
		if used[i] {
			continue
		}
		cluster := []*domain.Chargeback{cb}
		for j, other := range cbs {
			if i == j || used[j] {
				continue
			}
			diff := cb.DisputeDate.Sub(other.DisputeDate)
			if diff < 0 {
				diff = -diff
			}
			if diff <= window {
				cluster = append(cluster, other)
			}
		}
		if len(cluster) >= minCount {
			for _, c := range cluster {
				for idx, original := range cbs {
					if original == c {
						used[idx] = true
					}
				}
			}
			clusters = append(clusters, cluster)
		}
	}
	return clusters
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	result := ""
	for n > 0 {
		result = string(rune('0'+n%10)) + result
		n /= 10
	}
	return result
}
