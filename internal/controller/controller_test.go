package controller_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/controller"
	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/domain"
	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/repository"
	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/service"
)

func init() {
	gin.SetMode(gin.TestMode)
}

// --- Test router builder ---

type testDeps struct {
	txRepo repository.TransactionRepository
	cbRepo repository.ChargebackRepository
}

func buildTestRouter() (*gin.Engine, *testDeps) {
	txRepo := repository.NewTransactionRepository()
	cbRepo := repository.NewChargebackRepository()

	scoringSvc := service.NewScoringService()
	evidenceSvc := service.NewEvidenceService()
	chargebackSvc := service.NewChargebackService(cbRepo, txRepo, scoringSvc, evidenceSvc)
	analysisSvc := service.NewAnalysisService(cbRepo, txRepo, scoringSvc)
	fraudSvc := service.NewFraudService(cbRepo, txRepo)
	simulationSvc := service.NewSimulationService(cbRepo, txRepo, scoringSvc)

	chargebackCtrl := controller.NewChargebackController(chargebackSvc)
	analysisCtrl := controller.NewAnalysisController(analysisSvc)
	fraudCtrl := controller.NewFraudController(fraudSvc)
	simulationCtrl := controller.NewSimulationController(simulationSvc)

	r := gin.New()
	v1 := r.Group("/v1")
	v1.GET("/chargebacks", chargebackCtrl.List)
	v1.GET("/chargebacks/:id", chargebackCtrl.GetByID)
	v1.GET("/analysis", analysisCtrl.GetAnalysis)
	v1.GET("/fraud-patterns", fraudCtrl.GetPatterns)
	v1.POST("/simulation", simulationCtrl.Simulate)

	return r, &testDeps{txRepo: txRepo, cbRepo: cbRepo}
}

func seedOne(deps *testDeps, txID, cbID string, rc domain.ReasonCode, amount float64, country domain.Country) {
	tx := &domain.Transaction{
		TransactionID:  txID,
		CustomerID:     "CUST-001",
		Amount:         amount,
		Currency:       domain.CurrencyBRL,
		Country:        country,
		Category:       domain.CategoryElectronics,
		Timestamp:      time.Now().AddDate(0, 0, -20),
		DeliveryStatus: domain.DeliveryStatusDelivered,
	}
	cb := &domain.Chargeback{
		ChargebackID:  cbID,
		TransactionID: txID,
		ReasonCode:    rc,
		DisputeDate:   time.Now().AddDate(0, 0, -2),
		DeadlineDate:  time.Now().Add(5 * 24 * time.Hour),
		Evidence:      domain.Evidence{DeliveryConfirmation: true},
		Transaction:   tx,
	}
	_ = deps.txRepo.Save(tx)
	_ = deps.cbRepo.Save(cb)
}

// --- Chargeback controller tests ---

func TestChargebackController_List_OK(t *testing.T) {
	r, deps := buildTestRouter()
	seedOne(deps, "TXN-001", "CB-001", domain.ReasonCodeFraud, 200.0, domain.CountryBrazil)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/chargebacks", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("GET /chargebacks status = %d, want 200", w.Code)
	}

	var body map[string]any
	_ = json.NewDecoder(w.Body).Decode(&body)
	if body["data"] == nil {
		t.Error("response should contain 'data' field")
	}
}

func TestChargebackController_List_FilterByReasonCode(t *testing.T) {
	r, deps := buildTestRouter()
	seedOne(deps, "TXN-001", "CB-001", domain.ReasonCodeFraud, 200.0, domain.CountryBrazil)
	seedOne(deps, "TXN-002", "CB-002", domain.ReasonCodeNotReceived, 300.0, domain.CountryBrazil)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/chargebacks?reason_code=F", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("GET /chargebacks?reason_code=F status = %d, want 200", w.Code)
	}
}

func TestChargebackController_List_FilterByCountry(t *testing.T) {
	r, deps := buildTestRouter()
	seedOne(deps, "TXN-001", "CB-001", domain.ReasonCodeFraud, 200.0, domain.CountryBrazil)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/chargebacks?country=BR", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("GET /chargebacks?country=BR status = %d, want 200", w.Code)
	}
}

func TestChargebackController_List_FilterByDateRange(t *testing.T) {
	r, deps := buildTestRouter()
	seedOne(deps, "TXN-001", "CB-001", domain.ReasonCodeFraud, 200.0, domain.CountryBrazil)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/chargebacks?date_from=2020-01-01&date_to=2099-12-31", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("GET /chargebacks with date range status = %d, want 200", w.Code)
	}
}

func TestChargebackController_List_InvalidDateFrom(t *testing.T) {
	r, _ := buildTestRouter()

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/chargebacks?date_from=not-a-date", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("GET /chargebacks?date_from=invalid status = %d, want 400", w.Code)
	}
}

func TestChargebackController_List_InvalidDateTo(t *testing.T) {
	r, _ := buildTestRouter()

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/chargebacks?date_to=not-a-date", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("GET /chargebacks?date_to=invalid status = %d, want 400", w.Code)
	}
}

func TestChargebackController_List_SortOptions(t *testing.T) {
	r, deps := buildTestRouter()
	seedOne(deps, "TXN-001", "CB-001", domain.ReasonCodeFraud, 200.0, domain.CountryBrazil)
	seedOne(deps, "TXN-002", "CB-002", domain.ReasonCodeDuplicate, 800.0, domain.CountryMexico)

	for _, sortBy := range []string{"priority", "winnability", "amount", "deadline"} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/v1/chargebacks?sort_by="+sortBy, nil)
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Errorf("GET /chargebacks?sort_by=%s status = %d, want 200", sortBy, w.Code)
		}
	}
}

func TestChargebackController_List_Pagination(t *testing.T) {
	r, deps := buildTestRouter()
	seedOne(deps, "TXN-001", "CB-001", domain.ReasonCodeFraud, 200.0, domain.CountryBrazil)
	seedOne(deps, "TXN-002", "CB-002", domain.ReasonCodeFraud, 300.0, domain.CountryBrazil)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/chargebacks?page=1&limit=1", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("GET /chargebacks?page=1&limit=1 status = %d, want 200", w.Code)
	}
}

func TestChargebackController_GetByID_Found(t *testing.T) {
	r, deps := buildTestRouter()
	seedOne(deps, "TXN-001", "CB-001", domain.ReasonCodeFraud, 200.0, domain.CountryBrazil)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/chargebacks/CB-001", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("GET /chargebacks/CB-001 status = %d, want 200", w.Code)
	}

	var body map[string]any
	_ = json.NewDecoder(w.Body).Decode(&body)
	if body["chargeback"] == nil {
		t.Error("response should contain 'chargeback' field")
	}
	if body["evidence_recommendations"] == nil {
		t.Error("response should contain 'evidence_recommendations' field")
	}
}

func TestChargebackController_GetByID_NotFound(t *testing.T) {
	r, _ := buildTestRouter()

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/chargebacks/NONEXISTENT", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("GET /chargebacks/NONEXISTENT status = %d, want 404", w.Code)
	}
}

// --- Analysis controller tests ---

func TestAnalysisController_GetAnalysis_OK(t *testing.T) {
	r, deps := buildTestRouter()
	seedOne(deps, "TXN-001", "CB-001", domain.ReasonCodeFraud, 200.0, domain.CountryBrazil)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/analysis", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("GET /analysis status = %d, want 200", w.Code)
	}

	var body map[string]any
	_ = json.NewDecoder(w.Body).Decode(&body)
	if body["total_chargebacks"] == nil {
		t.Error("response should contain 'total_chargebacks'")
	}
}

func TestAnalysisController_GetAnalysis_Empty(t *testing.T) {
	r, _ := buildTestRouter()

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/analysis", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("GET /analysis (empty) status = %d, want 200", w.Code)
	}
}

// --- Fraud controller tests ---

func TestFraudController_GetPatterns_OK(t *testing.T) {
	r, _ := buildTestRouter()

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/fraud-patterns", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("GET /fraud-patterns status = %d, want 200", w.Code)
	}

	var body map[string]any
	_ = json.NewDecoder(w.Body).Decode(&body)
	if body["patterns"] == nil {
		t.Error("response should contain 'patterns'")
	}
}

// --- Simulation controller tests ---

func TestSimulationController_Simulate_FightAbove(t *testing.T) {
	r, deps := buildTestRouter()
	seedOne(deps, "TXN-001", "CB-001", domain.ReasonCodeDuplicate, 500.0, domain.CountryBrazil)

	payload := `{"strategy":"fight_above","threshold":50}`
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/simulation", bytes.NewBufferString(payload))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("POST /simulation (fight_above) status = %d, want 200", w.Code)
	}

	var body map[string]any
	_ = json.NewDecoder(w.Body).Decode(&body)
	if body["strategy"] == nil {
		t.Error("response should contain 'strategy'")
	}
}

func TestSimulationController_Simulate_RefundBelow(t *testing.T) {
	r, deps := buildTestRouter()
	seedOne(deps, "TXN-001", "CB-001", domain.ReasonCodeFraud, 30.0, domain.CountryMexico)

	payload := `{"strategy":"refund_below","amount":50}`
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/simulation", bytes.NewBufferString(payload))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("POST /simulation (refund_below) status = %d, want 200", w.Code)
	}
}

func TestSimulationController_Simulate_InvalidStrategy(t *testing.T) {
	r, _ := buildTestRouter()

	payload := `{"strategy":"invalid_strategy"}`
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/simulation", bytes.NewBufferString(payload))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("POST /simulation (invalid strategy) status = %d, want 400", w.Code)
	}
}

func TestSimulationController_Simulate_MissingStrategy(t *testing.T) {
	r, _ := buildTestRouter()

	payload := `{"threshold":70}`
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/simulation", bytes.NewBufferString(payload))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("POST /simulation (missing strategy) status = %d, want 400", w.Code)
	}
}

func TestSimulationController_Simulate_InvalidJSON(t *testing.T) {
	r, _ := buildTestRouter()

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/simulation", bytes.NewBufferString("{not json}"))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("POST /simulation (invalid JSON) status = %d, want 400", w.Code)
	}
}
