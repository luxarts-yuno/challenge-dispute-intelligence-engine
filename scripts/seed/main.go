package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"time"

	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/domain"
)

const (
	numTransactions = 500
	disputeRate     = 0.10 // ~10%
	seedRand        = 42
)

func main() {
	rng := rand.New(rand.NewSource(seedRand))

	transactions := generateTransactions(rng, numTransactions)
	chargebacks := generateChargebacks(rng, transactions)

	writeJSON("data/transactions.json", transactions)
	writeJSON("data/chargebacks.json", chargebacks)

	fmt.Printf("Generated %d transactions and %d chargebacks\n", len(transactions), len(chargebacks))
}

// --- Generators ---

func generateTransactions(rng *rand.Rand, n int) []*domain.Transaction {
	countries := []domain.Country{domain.CountryBrazil, domain.CountryColombia, domain.CountryMexico}
	currencies := map[domain.Country]domain.Currency{
		domain.CountryBrazil:   domain.CurrencyBRL,
		domain.CountryColombia: domain.CurrencyCOP,
		domain.CountryMexico:   domain.CurrencyMXN,
	}
	categories := []domain.Category{
		domain.CategoryElectronics,
		domain.CategoryAccessories,
		domain.CategoryHomeGoods,
	}
	statuses := []domain.DeliveryStatus{
		domain.DeliveryStatusDelivered,
		domain.DeliveryStatusDelivered,
		domain.DeliveryStatusDelivered, // 60% delivered
		domain.DeliveryStatusShipped,
		domain.DeliveryStatusPending,
		domain.DeliveryStatusFailed,
	}

	now := time.Now()
	startDate := now.AddDate(0, 0, -90)

	txs := make([]*domain.Transaction, 0, n)
	for i := 0; i < n; i++ {
		country := countries[rng.Intn(len(countries))]
		daysOffset := rng.Intn(90)
		txs = append(txs, &domain.Transaction{
			TransactionID:  fmt.Sprintf("TXN-%05d", i+1),
			CustomerID:     fmt.Sprintf("CUST-%04d", rng.Intn(200)+1),
			Amount:         randomAmount(rng),
			Currency:       currencies[country],
			Country:        country,
			Category:       categories[rng.Intn(len(categories))],
			Timestamp:      startDate.Add(time.Duration(daysOffset) * 24 * time.Hour),
			DeliveryStatus: statuses[rng.Intn(len(statuses))],
		})
	}
	return txs
}

func generateChargebacks(rng *rand.Rand, txs []*domain.Transaction) []*domain.Chargeback {
	// Weighted reason code pool matching F=30%, NR=25%, NAD=20%, D=10%, CNP=10%, U=5%
	reasonPool := []domain.ReasonCode{}
	weights := map[domain.ReasonCode]int{
		domain.ReasonCodeFraud:              30,
		domain.ReasonCodeNotReceived:        25,
		domain.ReasonCodeNotAsDescribed:     20,
		domain.ReasonCodeDuplicate:          10,
		domain.ReasonCodeCreditNotProcessed: 10,
		domain.ReasonCodeUnrecognized:       5,
	}
	for rc, w := range weights {
		for i := 0; i < w; i++ {
			reasonPool = append(reasonPool, rc)
		}
	}

	// Pick ~10% of transactions to dispute
	numDisputed := int(float64(len(txs)) * disputeRate)
	perm := rng.Perm(len(txs))
	disputed := perm[:numDisputed]

	chargebacks := make([]*domain.Chargeback, 0, numDisputed)
	for i, txIdx := range disputed {
		tx := txs[txIdx]
		rc := reasonPool[rng.Intn(len(reasonPool))]

		// Dispute happens 5-60 days after purchase
		daysToDispute := 5 + rng.Intn(55)
		disputeDate := tx.Timestamp.Add(time.Duration(daysToDispute) * 24 * time.Hour)
		deadlineDays := 7 + rng.Intn(4) // 7-10 days
		deadlineDate := disputeDate.Add(time.Duration(deadlineDays) * 24 * time.Hour)

		chargebacks = append(chargebacks, &domain.Chargeback{
			ChargebackID:  fmt.Sprintf("CB-%05d", i+1),
			TransactionID: tx.TransactionID,
			ReasonCode:    rc,
			DisputeDate:   disputeDate,
			DeadlineDate:  deadlineDate,
			Evidence:      generateEvidence(rng, rc),
		})
	}
	return chargebacks
}

func generateEvidence(rng *rand.Rand, rc domain.ReasonCode) domain.Evidence {
	ev := domain.Evidence{
		DeliveryConfirmation: rng.Float64() < 0.60,
		CustomerServiceNotes: rng.Float64() < 0.40,
		ProductPhotos:        rng.Float64() < 0.30,
		ThreeDSAuth:          rng.Float64() < 0.50,
	}

	if rc == domain.ReasonCodeNotReceived && rng.Float64() < 0.55 {
		ev.TrackingNumber = fmt.Sprintf("TRACK-%08d", rng.Intn(99999999))
	}
	if rc == domain.ReasonCodeCreditNotProcessed && rng.Float64() < 0.60 {
		ev.RefundTransactionID = fmt.Sprintf("REF-%08d", rng.Intn(99999999))
	}

	return ev
}

func randomAmount(rng *rand.Rand) float64 {
	// Weighted: more transactions in the $10-$500 range
	ranges := [][2]float64{{10, 100}, {100, 500}, {500, 1000}, {1000, 2000}}
	weights := []float64{0.45, 0.35, 0.12, 0.08}

	r := rng.Float64()
	cumulative := 0.0
	for i, w := range weights {
		cumulative += w
		if r <= cumulative {
			lo, hi := ranges[i][0], ranges[i][1]
			amount := lo + rng.Float64()*(hi-lo)
			return float64(int(amount*100)) / 100
		}
	}
	return 10.0
}

func writeJSON(path string, v any) {
	f, err := os.Create(path)
	if err != nil {
		panic(fmt.Sprintf("failed to create %s: %v", path, err))
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		panic(fmt.Sprintf("failed to encode %s: %v", path, err))
	}
}
