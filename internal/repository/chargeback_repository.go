package repository

import (
	"fmt"
	"time"

	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/domain"
)

type ChargebackFilters struct {
	ReasonCode *domain.ReasonCode
	Country    *domain.Country
	DateFrom   *time.Time
	DateTo     *time.Time
}

type ChargebackRepository interface {
	GetByID(id string) (*domain.Chargeback, error)
	GetAll() ([]*domain.Chargeback, error)
	GetFiltered(filters ChargebackFilters) ([]*domain.Chargeback, error)
	Save(cb *domain.Chargeback) error
	BulkSave(cbs []*domain.Chargeback) error
}

type inMemoryChargebackRepository struct {
	data map[string]*domain.Chargeback
}

func NewChargebackRepository() ChargebackRepository {
	return &inMemoryChargebackRepository{
		data: make(map[string]*domain.Chargeback),
	}
}

func (r *inMemoryChargebackRepository) GetByID(id string) (*domain.Chargeback, error) {
	cb, ok := r.data[id]
	if !ok {
		return nil, fmt.Errorf("chargeback %s not found", id)
	}
	return cb, nil
}

func (r *inMemoryChargebackRepository) GetAll() ([]*domain.Chargeback, error) {
	result := make([]*domain.Chargeback, 0, len(r.data))
	for _, cb := range r.data {
		result = append(result, cb)
	}
	return result, nil
}

func (r *inMemoryChargebackRepository) GetFiltered(filters ChargebackFilters) ([]*domain.Chargeback, error) {
	result := make([]*domain.Chargeback, 0)

	for _, cb := range r.data {
		if filters.ReasonCode != nil && cb.ReasonCode != *filters.ReasonCode {
			continue
		}
		if filters.Country != nil {
			if cb.Transaction == nil || cb.Transaction.Country != *filters.Country {
				continue
			}
		}
		if filters.DateFrom != nil && cb.DisputeDate.Before(*filters.DateFrom) {
			continue
		}
		if filters.DateTo != nil && cb.DisputeDate.After(*filters.DateTo) {
			continue
		}
		result = append(result, cb)
	}

	return result, nil
}

func (r *inMemoryChargebackRepository) Save(cb *domain.Chargeback) error {
	r.data[cb.ChargebackID] = cb
	return nil
}

func (r *inMemoryChargebackRepository) BulkSave(cbs []*domain.Chargeback) error {
	for _, cb := range cbs {
		r.data[cb.ChargebackID] = cb
	}
	return nil
}
