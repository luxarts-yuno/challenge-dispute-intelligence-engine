package controller_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

// --- ChargebackController error paths ---

func TestChargebackController_List_ServiceError(t *testing.T) {
	r := routerWithCBError()

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/chargebacks", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("GET /chargebacks (service error) status = %d, want 500", w.Code)
	}
}

// queryInt: numeric value < 1 (Atoi succeeds but v < 1 → returns default)
func TestChargebackController_List_PageZero(t *testing.T) {
	r, deps := buildTestRouter()
	seedOne(deps, "TXN-001", "CB-001", "F", 200.0, "BR")

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/chargebacks?page=0", nil)
	r.ServeHTTP(w, req)

	// page=0 → fallback to default (1) → should still return 200
	if w.Code != http.StatusOK {
		t.Errorf("GET /chargebacks?page=0 status = %d, want 200", w.Code)
	}
}

func TestChargebackController_List_LimitZero(t *testing.T) {
	r, deps := buildTestRouter()
	seedOne(deps, "TXN-001", "CB-001", "F", 200.0, "BR")

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/chargebacks?limit=0", nil)
	r.ServeHTTP(w, req)

	// limit=0 → fallback to default (20) → should still return 200
	if w.Code != http.StatusOK {
		t.Errorf("GET /chargebacks?limit=0 status = %d, want 200", w.Code)
	}
}

func TestChargebackController_List_NegativePage(t *testing.T) {
	r, _ := buildTestRouter()

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/chargebacks?page=-5", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("GET /chargebacks?page=-5 status = %d, want 200 (fallback to default)", w.Code)
	}
}

// --- AnalysisController error paths ---

func TestAnalysisController_GetAnalysis_ServiceError(t *testing.T) {
	r := routerWithAnalysisError()

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/analysis", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("GET /analysis (service error) status = %d, want 500", w.Code)
	}
}

// --- FraudController error paths ---

func TestFraudController_GetPatterns_ServiceError(t *testing.T) {
	r := routerWithFraudError()

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/fraud-patterns", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("GET /fraud-patterns (service error) status = %d, want 500", w.Code)
	}
}

// --- SimulationController error paths ---

func TestSimulationController_Simulate_ServiceError(t *testing.T) {
	r := routerWithSimulationError()

	payload := `{"strategy":"fight_above","threshold":70}`
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/simulation", bytes.NewBufferString(payload))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("POST /simulation (service error) status = %d, want 500", w.Code)
	}
}
