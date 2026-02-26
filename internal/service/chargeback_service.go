package service

import (
	"sort"

	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/domain"
	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/repository"
)

type ChargebackListParams struct {
	Filters  repository.ChargebackFilters
	SortBy   string // priority (default), winnability, amount, deadline
	Page     int
	Limit    int
}

type ChargebackListResult struct {
	Data       []*domain.Chargeback `json:"data"`
	Page       int                  `json:"page"`
	Limit      int                  `json:"limit"`
	Total      int                  `json:"total"`
	TotalPages int                  `json:"total_pages"`
}

type ChargebackDetailResult struct {
	Chargeback              *domain.Chargeback       `json:"chargeback"`
	EvidenceRecommendations []EvidenceRecommendation `json:"evidence_recommendations"`
}

type ChargebackService interface {
	List(params ChargebackListParams) (*ChargebackListResult, error)
	GetDetail(id string) (*ChargebackDetailResult, error)
}

type chargebackService struct {
	chargebackRepo  repository.ChargebackRepository
	transactionRepo repository.TransactionRepository
	scoring         ScoringService
	evidence        EvidenceService
}

func NewChargebackService(
	cbRepo repository.ChargebackRepository,
	txRepo repository.TransactionRepository,
	scoring ScoringService,
	evidence EvidenceService,
) ChargebackService {
	return &chargebackService{
		chargebackRepo:  cbRepo,
		transactionRepo: txRepo,
		scoring:         scoring,
		evidence:        evidence,
	}
}

func (s *chargebackService) List(params ChargebackListParams) (*ChargebackListResult, error) {
	chargebacks, err := s.chargebackRepo.GetFiltered(params.Filters)
	if err != nil {
		return nil, err
	}

	// Enrich with transaction data and compute scores
	for _, cb := range chargebacks {
		s.enrich(cb)
	}

	// Sort
	s.sort(chargebacks, params.SortBy)

	total := len(chargebacks)

	// Paginate
	page := params.Page
	if page < 1 {
		page = 1
	}
	limit := params.Limit
	if limit < 1 || limit > 100 {
		limit = 20
	}

	start := (page - 1) * limit
	end := start + limit
	if start >= total {
		chargebacks = []*domain.Chargeback{}
	} else {
		if end > total {
			end = total
		}
		chargebacks = chargebacks[start:end]
	}

	totalPages := (total + limit - 1) / limit

	return &ChargebackListResult{
		Data:       chargebacks,
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

func (s *chargebackService) GetDetail(id string) (*ChargebackDetailResult, error) {
	cb, err := s.chargebackRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	s.enrich(cb)

	return &ChargebackDetailResult{
		Chargeback:              cb,
		EvidenceRecommendations: s.evidence.GetRecommendations(cb.ReasonCode),
	}, nil
}

func (s *chargebackService) enrich(cb *domain.Chargeback) {
	if cb.Transaction == nil {
		tx, err := s.transactionRepo.GetByID(cb.TransactionID)
		if err == nil {
			cb.Transaction = tx
		}
	}
	cb.WinnabilityScore = s.scoring.CalculateWinnability(cb)
	cb.PriorityScore = s.scoring.CalculatePriority(cb)
}

func (s *chargebackService) sort(chargebacks []*domain.Chargeback, sortBy string) {
	sort.Slice(chargebacks, func(i, j int) bool {
		a, b := chargebacks[i], chargebacks[j]
		switch sortBy {
		case "winnability":
			return a.WinnabilityScore > b.WinnabilityScore
		case "amount":
			if a.Transaction != nil && b.Transaction != nil {
				return a.Transaction.Amount > b.Transaction.Amount
			}
			return false
		case "deadline":
			return a.DeadlineDate.Before(b.DeadlineDate)
		default: // priority
			return a.PriorityScore > b.PriorityScore
		}
	})
}
