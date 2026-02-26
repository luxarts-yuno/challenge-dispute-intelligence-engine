package controller_test

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/controller"
	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/domain"
	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/service"
)

var errService = errors.New("service error")

// --- Mock: ChargebackService ---

type mockChargebackService struct {
	listErr   error
	detailErr error
}

func (m *mockChargebackService) List(_ service.ChargebackListParams) (*service.ChargebackListResult, error) {
	if m.listErr != nil {
		return nil, m.listErr
	}
	return &service.ChargebackListResult{Data: []*domain.Chargeback{}}, nil
}

func (m *mockChargebackService) GetDetail(_ string) (*service.ChargebackDetailResult, error) {
	if m.detailErr != nil {
		return nil, m.detailErr
	}
	return &service.ChargebackDetailResult{Chargeback: &domain.Chargeback{}}, nil
}

// --- Mock: AnalysisService ---

type mockAnalysisService struct{ err error }

func (m *mockAnalysisService) GetAnalysis() (*service.AnalysisResult, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &service.AnalysisResult{}, nil
}

// --- Mock: FraudService ---

type mockFraudService struct{ err error }

func (m *mockFraudService) DetectPatterns() (*service.FraudPatternsResult, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &service.FraudPatternsResult{Patterns: []service.FraudPattern{}}, nil
}

// --- Mock: SimulationService ---

type mockSimulationService struct{ err error }

func (m *mockSimulationService) Simulate(_ service.SimulationRequest) (*service.SimulationResult, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &service.SimulationResult{}, nil
}

// --- Router builder con mocks ---

func buildMockRouter(
	cbSvc service.ChargebackService,
	anSvc service.AnalysisService,
	frSvc service.FraudService,
	siSvc service.SimulationService,
) *gin.Engine {
	r := gin.New()
	v1 := r.Group("/v1")
	v1.GET("/chargebacks", controller.NewChargebackController(cbSvc).List)
	v1.GET("/chargebacks/:id", controller.NewChargebackController(cbSvc).GetByID)
	v1.GET("/analysis", controller.NewAnalysisController(anSvc).GetAnalysis)
	v1.GET("/fraud-patterns", controller.NewFraudController(frSvc).GetPatterns)
	v1.POST("/simulation", controller.NewSimulationController(siSvc).Simulate)
	return r
}

// shorthand: router with all mocks happy-path except the one being tested
func routerWithCBError() *gin.Engine {
	return buildMockRouter(
		&mockChargebackService{listErr: errService},
		&mockAnalysisService{},
		&mockFraudService{},
		&mockSimulationService{},
	)
}

func routerWithAnalysisError() *gin.Engine {
	return buildMockRouter(
		&mockChargebackService{},
		&mockAnalysisService{err: errService},
		&mockFraudService{},
		&mockSimulationService{},
	)
}

func routerWithFraudError() *gin.Engine {
	return buildMockRouter(
		&mockChargebackService{},
		&mockAnalysisService{},
		&mockFraudService{err: errService},
		&mockSimulationService{},
	)
}

func routerWithSimulationError() *gin.Engine {
	return buildMockRouter(
		&mockChargebackService{},
		&mockAnalysisService{},
		&mockFraudService{},
		&mockSimulationService{err: errService},
	)
}

// Unused import guard
var _ = http.StatusOK
