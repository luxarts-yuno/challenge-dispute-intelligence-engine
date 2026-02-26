package router

import (
	"github.com/gin-gonic/gin"
	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/controller"
	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/middleware"
)

type Router struct {
	engine           *gin.Engine
	chargebackCtrl   *controller.ChargebackController
	analysisCtrl     *controller.AnalysisController
	fraudCtrl        *controller.FraudController
	simulationCtrl   *controller.SimulationController
}

func New(
	chargebackCtrl *controller.ChargebackController,
	analysisCtrl *controller.AnalysisController,
	fraudCtrl *controller.FraudController,
	simulationCtrl *controller.SimulationController,
) *Router {
	engine := gin.New()
	engine.Use(middleware.Recovery())
	engine.Use(middleware.Logger())

	r := &Router{
		engine:         engine,
		chargebackCtrl: chargebackCtrl,
		analysisCtrl:   analysisCtrl,
		fraudCtrl:      fraudCtrl,
		simulationCtrl: simulationCtrl,
	}
	r.registerRoutes()
	return r
}

func (r *Router) registerRoutes() {
	v1 := r.engine.Group("/v1")

	// Chargeback priority queue
	v1.GET("/chargebacks", r.chargebackCtrl.List)
	v1.GET("/chargebacks/:id", r.chargebackCtrl.GetByID)

	// Aggregate analysis
	v1.GET("/analysis", r.analysisCtrl.GetAnalysis)

	// Stretch A: fraud pattern detection
	v1.GET("/fraud-patterns", r.fraudCtrl.GetPatterns)

	// Stretch B: financial impact simulation
	v1.POST("/simulation", r.simulationCtrl.Simulate)
}

func (r *Router) Engine() *gin.Engine {
	return r.engine
}
