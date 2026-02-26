package main

import (
	"encoding/json"
	"log"
	"os"

	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/controller"
	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/domain"
	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/repository"
	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/router"
	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/service"
)

func main() {
	// Repositories
	txRepo := repository.NewTransactionRepository()
	cbRepo := repository.NewChargebackRepository()

	// Load seed data
	if err := loadTransactions(txRepo, "data/transactions.json"); err != nil {
		log.Fatalf("failed to load transactions: %v", err)
	}
	if err := loadChargebacks(cbRepo, txRepo, "data/chargebacks.json"); err != nil {
		log.Fatalf("failed to load chargebacks: %v", err)
	}

	// Services
	scoringSvc := service.NewScoringService()
	evidenceSvc := service.NewEvidenceService()
	chargebackSvc := service.NewChargebackService(cbRepo, txRepo, scoringSvc, evidenceSvc)
	analysisSvc := service.NewAnalysisService(cbRepo, txRepo, scoringSvc)
	fraudSvc := service.NewFraudService(cbRepo, txRepo)
	simulationSvc := service.NewSimulationService(cbRepo, txRepo, scoringSvc)

	// Controllers
	chargebackCtrl := controller.NewChargebackController(chargebackSvc)
	analysisCtrl := controller.NewAnalysisController(analysisSvc)
	fraudCtrl := controller.NewFraudController(fraudSvc)
	simulationCtrl := controller.NewSimulationController(simulationSvc)

	// Router
	r := router.New(chargebackCtrl, analysisCtrl, fraudCtrl, simulationCtrl)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on :%s", port)
	if err := r.Engine().Run(":" + port); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func loadTransactions(repo repository.TransactionRepository, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	var txs []*domain.Transaction
	if err := json.NewDecoder(f).Decode(&txs); err != nil {
		return err
	}
	return repo.BulkSave(txs)
}

func loadChargebacks(cbRepo repository.ChargebackRepository, txRepo repository.TransactionRepository, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	var cbs []*domain.Chargeback
	if err := json.NewDecoder(f).Decode(&cbs); err != nil {
		return err
	}

	// Pre-attach transaction to each chargeback for efficient filtering
	for _, cb := range cbs {
		tx, err := txRepo.GetByID(cb.TransactionID)
		if err == nil {
			cb.Transaction = tx
		}
	}

	return cbRepo.BulkSave(cbs)
}
