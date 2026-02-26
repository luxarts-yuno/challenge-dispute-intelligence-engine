package repository

import (
	"fmt"

	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/domain"
)

type TransactionRepository interface {
	GetByID(id string) (*domain.Transaction, error)
	GetAll() ([]*domain.Transaction, error)
	Save(tx *domain.Transaction) error
	BulkSave(txs []*domain.Transaction) error
}

type inMemoryTransactionRepository struct {
	data map[string]*domain.Transaction
}

func NewTransactionRepository() TransactionRepository {
	return &inMemoryTransactionRepository{
		data: make(map[string]*domain.Transaction),
	}
}

func (r *inMemoryTransactionRepository) GetByID(id string) (*domain.Transaction, error) {
	tx, ok := r.data[id]
	if !ok {
		return nil, fmt.Errorf("transaction %s not found", id)
	}
	return tx, nil
}

func (r *inMemoryTransactionRepository) GetAll() ([]*domain.Transaction, error) {
	result := make([]*domain.Transaction, 0, len(r.data))
	for _, tx := range r.data {
		result = append(result, tx)
	}
	return result, nil
}

func (r *inMemoryTransactionRepository) Save(tx *domain.Transaction) error {
	r.data[tx.TransactionID] = tx
	return nil
}

func (r *inMemoryTransactionRepository) BulkSave(txs []*domain.Transaction) error {
	for _, tx := range txs {
		r.data[tx.TransactionID] = tx
	}
	return nil
}
