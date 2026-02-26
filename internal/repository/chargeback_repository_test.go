package repository_test

import (
	"testing"
	"time"

	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/domain"
	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/repository"
)

func newCB(id, txID string, rc domain.ReasonCode, tx *domain.Transaction) *domain.Chargeback {
	now := time.Now()
	return &domain.Chargeback{
		ChargebackID:  id,
		TransactionID: txID,
		ReasonCode:    rc,
		DisputeDate:   now,
		DeadlineDate:  now.Add(8 * 24 * time.Hour),
		Evidence:      domain.Evidence{DeliveryConfirmation: true},
		Transaction:   tx,
	}
}

func TestChargebackRepository_SaveAndGetByID(t *testing.T) {
	repo := repository.NewChargebackRepository()
	cb := newCB("CB-001", "TXN-001", domain.ReasonCodeFraud, nil)

	if err := repo.Save(cb); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	got, err := repo.GetByID("CB-001")
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}
	if got.ChargebackID != "CB-001" {
		t.Errorf("GetByID() ChargebackID = %v, want CB-001", got.ChargebackID)
	}
}

func TestChargebackRepository_GetByID_NotFound(t *testing.T) {
	repo := repository.NewChargebackRepository()

	_, err := repo.GetByID("NONEXISTENT")
	if err == nil {
		t.Error("GetByID() expected error for nonexistent ID, got nil")
	}
}

func TestChargebackRepository_GetAll(t *testing.T) {
	repo := repository.NewChargebackRepository()
	cbs := []*domain.Chargeback{
		newCB("CB-001", "TXN-001", domain.ReasonCodeFraud, nil),
		newCB("CB-002", "TXN-002", domain.ReasonCodeNotReceived, nil),
	}
	_ = repo.BulkSave(cbs)

	got, err := repo.GetAll()
	if err != nil {
		t.Fatalf("GetAll() error = %v", err)
	}
	if len(got) != 2 {
		t.Errorf("GetAll() len = %d, want 2", len(got))
	}
}

func TestChargebackRepository_GetFiltered_ByReasonCode(t *testing.T) {
	repo := repository.NewChargebackRepository()
	_ = repo.BulkSave([]*domain.Chargeback{
		newCB("CB-001", "TXN-001", domain.ReasonCodeFraud, nil),
		newCB("CB-002", "TXN-002", domain.ReasonCodeNotReceived, nil),
		newCB("CB-003", "TXN-003", domain.ReasonCodeFraud, nil),
	})

	rc := domain.ReasonCodeFraud
	got, err := repo.GetFiltered(repository.ChargebackFilters{ReasonCode: &rc})
	if err != nil {
		t.Fatalf("GetFiltered() error = %v", err)
	}
	if len(got) != 2 {
		t.Errorf("GetFiltered(F) len = %d, want 2", len(got))
	}
}

func TestChargebackRepository_GetFiltered_ByCountry(t *testing.T) {
	repo := repository.NewChargebackRepository()
	txBR := newTx("TXN-001", "CUST-001", 100.0, domain.CountryBrazil)
	txMX := newTx("TXN-002", "CUST-002", 200.0, domain.CountryMexico)

	_ = repo.BulkSave([]*domain.Chargeback{
		newCB("CB-001", "TXN-001", domain.ReasonCodeFraud, txBR),
		newCB("CB-002", "TXN-002", domain.ReasonCodeFraud, txMX),
	})

	country := domain.CountryBrazil
	got, err := repo.GetFiltered(repository.ChargebackFilters{Country: &country})
	if err != nil {
		t.Fatalf("GetFiltered() error = %v", err)
	}
	if len(got) != 1 {
		t.Errorf("GetFiltered(BR) len = %d, want 1", len(got))
	}
}

func TestChargebackRepository_GetFiltered_ByDateRange(t *testing.T) {
	repo := repository.NewChargebackRepository()
	base := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)

	cb1 := newCB("CB-001", "TXN-001", domain.ReasonCodeFraud, nil)
	cb1.DisputeDate = base.AddDate(0, 0, -10)

	cb2 := newCB("CB-002", "TXN-002", domain.ReasonCodeFraud, nil)
	cb2.DisputeDate = base

	cb3 := newCB("CB-003", "TXN-003", domain.ReasonCodeFraud, nil)
	cb3.DisputeDate = base.AddDate(0, 0, 10)

	_ = repo.BulkSave([]*domain.Chargeback{cb1, cb2, cb3})

	from := base.AddDate(0, 0, -5)
	to := base.AddDate(0, 0, 5)
	got, err := repo.GetFiltered(repository.ChargebackFilters{DateFrom: &from, DateTo: &to})
	if err != nil {
		t.Fatalf("GetFiltered() error = %v", err)
	}
	if len(got) != 1 {
		t.Errorf("GetFiltered(date range) len = %d, want 1", len(got))
	}
}

func TestChargebackRepository_GetFiltered_NoFilters(t *testing.T) {
	repo := repository.NewChargebackRepository()
	_ = repo.BulkSave([]*domain.Chargeback{
		newCB("CB-001", "TXN-001", domain.ReasonCodeFraud, nil),
		newCB("CB-002", "TXN-002", domain.ReasonCodeNotReceived, nil),
	})

	got, err := repo.GetFiltered(repository.ChargebackFilters{})
	if err != nil {
		t.Fatalf("GetFiltered() error = %v", err)
	}
	if len(got) != 2 {
		t.Errorf("GetFiltered(no filters) len = %d, want 2", len(got))
	}
}

func TestChargebackRepository_GetFiltered_CountryWithoutTransaction(t *testing.T) {
	repo := repository.NewChargebackRepository()
	// CB with no transaction attached — country filter should skip it
	_ = repo.Save(newCB("CB-001", "TXN-001", domain.ReasonCodeFraud, nil))

	country := domain.CountryBrazil
	got, err := repo.GetFiltered(repository.ChargebackFilters{Country: &country})
	if err != nil {
		t.Fatalf("GetFiltered() error = %v", err)
	}
	if len(got) != 0 {
		t.Errorf("GetFiltered(country, no tx) len = %d, want 0", len(got))
	}
}

func TestChargebackRepository_BulkSave(t *testing.T) {
	repo := repository.NewChargebackRepository()
	cbs := []*domain.Chargeback{
		newCB("CB-A", "TXN-001", domain.ReasonCodeFraud, nil),
		newCB("CB-B", "TXN-002", domain.ReasonCodeDuplicate, nil),
	}
	if err := repo.BulkSave(cbs); err != nil {
		t.Fatalf("BulkSave() error = %v", err)
	}
	for _, cb := range cbs {
		if _, err := repo.GetByID(cb.ChargebackID); err != nil {
			t.Errorf("GetByID(%s) after BulkSave error = %v", cb.ChargebackID, err)
		}
	}
}
