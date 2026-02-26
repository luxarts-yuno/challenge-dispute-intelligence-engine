package repository_test

import (
	"testing"
	"time"

	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/domain"
	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/repository"
)

func newTx(id, customerID string, amount float64, country domain.Country) *domain.Transaction {
	return &domain.Transaction{
		TransactionID:  id,
		CustomerID:     customerID,
		Amount:         amount,
		Currency:       domain.CurrencyBRL,
		Country:        country,
		Category:       domain.CategoryElectronics,
		Timestamp:      time.Now(),
		DeliveryStatus: domain.DeliveryStatusDelivered,
	}
}

func TestTransactionRepository_SaveAndGetByID(t *testing.T) {
	repo := repository.NewTransactionRepository()
	tx := newTx("TXN-001", "CUST-001", 100.0, domain.CountryBrazil)

	if err := repo.Save(tx); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	got, err := repo.GetByID("TXN-001")
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}
	if got.TransactionID != "TXN-001" {
		t.Errorf("GetByID() TransactionID = %v, want TXN-001", got.TransactionID)
	}
}

func TestTransactionRepository_GetByID_NotFound(t *testing.T) {
	repo := repository.NewTransactionRepository()

	_, err := repo.GetByID("NONEXISTENT")
	if err == nil {
		t.Error("GetByID() expected error for nonexistent ID, got nil")
	}
}

func TestTransactionRepository_GetAll(t *testing.T) {
	repo := repository.NewTransactionRepository()
	txs := []*domain.Transaction{
		newTx("TXN-001", "CUST-001", 100.0, domain.CountryBrazil),
		newTx("TXN-002", "CUST-002", 200.0, domain.CountryColombia),
		newTx("TXN-003", "CUST-003", 300.0, domain.CountryMexico),
	}
	if err := repo.BulkSave(txs); err != nil {
		t.Fatalf("BulkSave() error = %v", err)
	}

	got, err := repo.GetAll()
	if err != nil {
		t.Fatalf("GetAll() error = %v", err)
	}
	if len(got) != 3 {
		t.Errorf("GetAll() len = %d, want 3", len(got))
	}
}

func TestTransactionRepository_GetAll_Empty(t *testing.T) {
	repo := repository.NewTransactionRepository()

	got, err := repo.GetAll()
	if err != nil {
		t.Fatalf("GetAll() error = %v", err)
	}
	if len(got) != 0 {
		t.Errorf("GetAll() len = %d, want 0", len(got))
	}
}

func TestTransactionRepository_BulkSave(t *testing.T) {
	repo := repository.NewTransactionRepository()
	txs := []*domain.Transaction{
		newTx("TXN-A", "CUST-001", 50.0, domain.CountryBrazil),
		newTx("TXN-B", "CUST-002", 75.0, domain.CountryMexico),
	}

	if err := repo.BulkSave(txs); err != nil {
		t.Fatalf("BulkSave() error = %v", err)
	}

	for _, tx := range txs {
		got, err := repo.GetByID(tx.TransactionID)
		if err != nil {
			t.Errorf("GetByID(%s) error = %v", tx.TransactionID, err)
		}
		if got.Amount != tx.Amount {
			t.Errorf("GetByID(%s) Amount = %v, want %v", tx.TransactionID, got.Amount, tx.Amount)
		}
	}
}

func TestTransactionRepository_Save_Overwrite(t *testing.T) {
	repo := repository.NewTransactionRepository()
	tx := newTx("TXN-001", "CUST-001", 100.0, domain.CountryBrazil)
	_ = repo.Save(tx)

	updated := newTx("TXN-001", "CUST-001", 999.0, domain.CountryBrazil)
	_ = repo.Save(updated)

	got, _ := repo.GetByID("TXN-001")
	if got.Amount != 999.0 {
		t.Errorf("Save() overwrite Amount = %v, want 999.0", got.Amount)
	}
}
